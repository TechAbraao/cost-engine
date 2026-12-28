package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/TechAbraao/cost-engine/internal/calculator"
	"github.com/TechAbraao/cost-engine/internal/schemas"
	"github.com/TechAbraao/cost-engine/internal/validators"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/pricing"
	"github.com/aws/aws-sdk-go-v2/service/pricing/types"
)

type s3PricingClient interface {
	GetProducts(context.Context, *pricing.GetProductsInput, ...func(*pricing.Options)) (*pricing.GetProductsOutput, error)
}

type S3RequestEstimate struct {
	PutPricePerRequestUSD float64
	GetPricePerRequestUSD float64
	PutTotalUSD           float64
	GetTotalUSD           float64
	TotalUSD              float64
}

func ResolveS3Configuration(args []string) (schemas.S3Input, error) {
	if len(args) == 0 {
		config, err := calculator.LoadCompareConfig(calculator.CalculatorConfigFile)
		if err != nil {
			return schemas.S3Input{}, err
		}
		if !strings.EqualFold(strings.TrimSpace(config.Service), "S3") {
			return schemas.S3Input{}, fmt.Errorf("serviço inválido em %s: esperado S3, encontrado %q", calculator.CalculatorConfigFile, config.Service)
		}
		if len(config.CurrentResourceSettings) == 0 {
			return schemas.S3Input{}, fmt.Errorf("currentResourceSettings não pode estar vazio em %s", calculator.CalculatorConfigFile)
		}
		if err := validators.ValidateS3CurrentResourceSettings(config.CurrentResourceSettings); err != nil {
			return schemas.S3Input{}, err
		}

		var input schemas.S3Input
		if err := json.Unmarshal(config.CurrentResourceSettings, &input); err != nil {
			return schemas.S3Input{}, fmt.Errorf("interpretar currentResourceSettings do S3: %w", err)
		}
		input.StorageClass = strings.ToUpper(strings.TrimSpace(input.StorageClass))
		if strings.TrimSpace(input.Region) == "" {
			input.Region = validators.DEFAULT_REGION
		}
		return input, nil
	}

	if err := validators.ValidateS3Args(args); err != nil {
		return schemas.S3Input{}, err
	}

	putRequests, err := strconv.Atoi(strings.TrimSpace(args[1]))
	if err != nil {
		return schemas.S3Input{}, fmt.Errorf("converter quantidade de requisições PUT: %w", err)
	}
	getRequests, err := strconv.Atoi(strings.TrimSpace(args[2]))
	if err != nil {
		return schemas.S3Input{}, fmt.Errorf("converter quantidade de requisições GET: %w", err)
	}

	region := validators.DEFAULT_REGION
	if len(args) == 4 && strings.TrimSpace(args[3]) != "" {
		region = strings.TrimSpace(args[3])
	}
	return schemas.S3Input{
		Region:       region,
		StorageClass: strings.ToUpper(strings.TrimSpace(args[0])),
		PutRequests:  putRequests,
		GetRequests:  getRequests,
	}, nil
}

func GetAWSS3RequestEstimate(ctx context.Context, client s3PricingClient, input schemas.S3Input) (S3RequestEstimate, error) {
	region := strings.TrimSpace(input.Region)
	if region == "" {
		region = validators.DEFAULT_REGION
	}

	putPrice, err := getAWSS3RequestPrice(ctx, client, region, "S3-API-Tier1", "Requests-Tier1")
	if err != nil {
		return S3RequestEstimate{}, fmt.Errorf("consultar preço de requisições PUT: %w", err)
	}
	getPrice, err := getAWSS3RequestPrice(ctx, client, region, "S3-API-Tier2", "Requests-Tier2")
	if err != nil {
		return S3RequestEstimate{}, fmt.Errorf("consultar preço de requisições GET: %w", err)
	}

	putTotal := float64(input.PutRequests) * putPrice
	getTotal := float64(input.GetRequests) * getPrice
	return S3RequestEstimate{
		PutPricePerRequestUSD: putPrice,
		GetPricePerRequestUSD: getPrice,
		PutTotalUSD:           putTotal,
		GetTotalUSD:           getTotal,
		TotalUSD:              putTotal + getTotal,
	}, nil
}

func getAWSS3RequestPrice(ctx context.Context, client s3PricingClient, region, group, usageType string) (float64, error) {
	output, err := client.GetProducts(ctx, &pricing.GetProductsInput{
		ServiceCode: aws.String("AmazonS3"),
		Filters: []types.Filter{
			{Type: types.FilterTypeTermMatch, Field: aws.String("regionCode"), Value: aws.String(region)},
			{Type: types.FilterTypeTermMatch, Field: aws.String("group"), Value: aws.String(group)},
		},
		MaxResults: aws.Int32(100),
	})
	if err != nil {
		return 0, fmt.Errorf("consultar AWS Pricing: %w", err)
	}

	for _, price := range output.PriceList {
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
		if product.Product.ProductFamily != "API Request" || product.Product.Attributes["usagetype"] != usageType {
			continue
		}

		for _, term := range product.Terms.OnDemand {
			for _, dimension := range term.PriceDimensions {
				if dimension.Unit != "Requests" {
					continue
				}
				price, err := strconv.ParseFloat(dimension.PricePerUnit["USD"], 64)
				if err != nil {
					return 0, fmt.Errorf("converter tarifa de requisição para USD: %w", err)
				}
				return price, nil
			}
		}
	}

	return 0, fmt.Errorf("nenhum preço por requisição encontrado para %s na região %s", group, region)
}
