package services

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/TechAbraao/cost-engine/internal/calculator"
	"github.com/TechAbraao/cost-engine/internal/schemas"
	"github.com/TechAbraao/cost-engine/internal/validators"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/pricing"
	"github.com/aws/aws-sdk-go-v2/service/pricing/types"
)

type gluePricingClient interface {
	GetProducts(context.Context, *pricing.GetProductsInput, ...func(*pricing.Options)) (*pricing.GetProductsOutput, error)
}

type GlueEstimate struct {
	PricePerDPUHourUSD      float64
	WorkerDPU               float64
	TotalDPU                float64
	BillableDurationMinutes float64
	TotalDPUHours           float64
	TotalUSD                float64
}

func ResolveGlueConfiguration(args []string) (schemas.GlueInput, error) {
	if len(args) == 0 {
		config, err := calculator.LoadCalculatorConfig(calculator.CalculatorConfigFile)
		if err != nil {
			return schemas.GlueInput{}, err
		}
		if !strings.EqualFold(strings.TrimSpace(config.Service), "GLUE") {
			return schemas.GlueInput{}, fmt.Errorf("serviço inválido em %s: esperado GLUE, encontrado %q", calculator.CalculatorConfigFile, config.Service)
		}
		if len(config.CurrentResourceSettings) == 0 {
			return schemas.GlueInput{}, fmt.Errorf("currentResourceSettings não pode estar vazio em %s", calculator.CalculatorConfigFile)
		}
		if err := validators.ValidateGlueCurrentResourceSettings(config.CurrentResourceSettings); err != nil {
			return schemas.GlueInput{}, err
		}
		var input schemas.GlueInput
		if err := json.Unmarshal(config.CurrentResourceSettings, &input); err != nil {
			return schemas.GlueInput{}, fmt.Errorf("interpretar currentResourceSettings do Glue: %w", err)
		}
		input.Region = strings.TrimSpace(input.Region)
		if input.Region == "" {
			input.Region = validators.DEFAULT_REGION
		}
		input.WorkerType, _, err = validators.NormalizeGlueWorkerType(input.WorkerType)
		if err != nil {
			return schemas.GlueInput{}, err
		}
		return input, nil
	}

	if err := validators.ValidateGlueArgs(args); err != nil {
		return schemas.GlueInput{}, err
	}
	numberOfWorkers, _ := strconv.Atoi(strings.TrimSpace(args[1]))
	runs, _ := strconv.ParseInt(strings.TrimSpace(args[2]), 10, 64)
	durationMinutes, _ := strconv.ParseFloat(strings.TrimSpace(args[3]), 64)
	region := validators.DEFAULT_REGION
	if len(args) == 5 {
		region = strings.TrimSpace(args[4])
	}
	workerType, _, _ := validators.NormalizeGlueWorkerType(args[0])
	return schemas.GlueInput{
		Region:                 region,
		WorkerType:             workerType,
		NumberOfWorkers:        numberOfWorkers,
		Runs:                   runs,
		AverageDurationMinutes: durationMinutes,
	}, nil
}

func GetAWSGlueEstimate(ctx context.Context, client gluePricingClient, input schemas.GlueInput) (GlueEstimate, error) {
	region := strings.TrimSpace(input.Region)
	if region == "" {
		region = validators.DEFAULT_REGION
	}
	_, workerDPU, err := validators.NormalizeGlueWorkerType(input.WorkerType)
	if err != nil {
		return GlueEstimate{}, err
	}
	if input.NumberOfWorkers < 1 || input.Runs < 0 || input.AverageDurationMinutes < 0 || math.IsNaN(input.AverageDurationMinutes) || math.IsInf(input.AverageDurationMinutes, 0) {
		return GlueEstimate{}, fmt.Errorf("número de workers, execuções e duração média do Glue são inválidos")
	}

	pricePerDPUHour, err := getAWSGlueDPUHourlyPrice(ctx, client, region)
	if err != nil {
		return GlueEstimate{}, fmt.Errorf("consultar preço de execução ETL Glue: %w", err)
	}
	billableDuration := input.AverageDurationMinutes
	if input.Runs > 0 && billableDuration < 1 {
		billableDuration = 1
	}
	totalDPU := workerDPU * float64(input.NumberOfWorkers)
	totalDPUHours := totalDPU * billableDuration / 60 * float64(input.Runs)
	return GlueEstimate{
		PricePerDPUHourUSD:      pricePerDPUHour,
		WorkerDPU:               workerDPU,
		TotalDPU:                totalDPU,
		BillableDurationMinutes: billableDuration,
		TotalDPUHours:           totalDPUHours,
		TotalUSD:                totalDPUHours * pricePerDPUHour,
	}, nil
}

func getAWSGlueDPUHourlyPrice(ctx context.Context, client gluePricingClient, region string) (float64, error) {
	result, err := client.GetProducts(ctx, &pricing.GetProductsInput{
		ServiceCode: aws.String("AWSGlue"),
		Filters: []types.Filter{
			{Type: types.FilterTypeTermMatch, Field: aws.String("regionCode"), Value: aws.String(region)},
			{Type: types.FilterTypeTermMatch, Field: aws.String("group"), Value: aws.String("ETL Job run")},
		},
		MaxResults: aws.Int32(100),
	})
	if err != nil {
		return 0, fmt.Errorf("consultar AWS Pricing: %w", err)
	}

	for _, price := range result.PriceList {
		var product struct {
			Product struct {
				ProductFamily string            `json:"productFamily"`
				Attributes    map[string]string `json:"attributes"`
			} `json:"product"`
			Terms struct {
				OnDemand map[string]struct {
					PriceDimensions map[string]struct {
						Unit         string            `json:"unit"`
						PricePerUnit map[string]string `json:"pricePerUnit"`
					} `json:"priceDimensions"`
				} `json:"OnDemand"`
			} `json:"terms"`
		}
		if err := json.Unmarshal([]byte(price), &product); err != nil {
			return 0, fmt.Errorf("interpretar resposta da AWS Pricing: %w", err)
		}
		if product.Product.ProductFamily != "AWS Glue" || product.Product.Attributes["group"] != "ETL Job run" || !strings.HasSuffix(product.Product.Attributes["usagetype"], "-ETL-DPU-Hour") {
			continue
		}
		for _, term := range product.Terms.OnDemand {
			for _, dimension := range term.PriceDimensions {
				if dimension.Unit != "DPU-Hour" {
					continue
				}
				pricePerDPUHour, err := strconv.ParseFloat(dimension.PricePerUnit["USD"], 64)
				if err != nil {
					return 0, fmt.Errorf("converter tarifa Glue para USD: %w", err)
				}
				if pricePerDPUHour > 0 {
					return pricePerDPUHour, nil
				}
			}
		}
	}
	return 0, fmt.Errorf("nenhum preço On-Demand por DPU-Hour encontrado para ETL Job run na região %s", region)

}
