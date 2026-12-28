package services

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/TechAbraao/cost-engine/internal/calculator"
	"github.com/TechAbraao/cost-engine/internal/schemas"
	"github.com/TechAbraao/cost-engine/internal/validators"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/pricing"
	"github.com/aws/aws-sdk-go-v2/service/pricing/types"
)

type lambdaPricingClient interface {
	GetProducts(context.Context, *pricing.GetProductsInput, ...func(*pricing.Options)) (*pricing.GetProductsOutput, error)
}

type LambdaEstimate struct {
	RequestPricePerRequestUSD float64
	DurationPricePerGBSecond  float64
	BilledGBSeconds           float64
	RequestCostUSD            float64
	DurationCostUSD           float64
	TotalUSD                  float64
}

type lambdaPriceTier struct {
	beginRange float64
	price      float64
}

func ResolveLambdaConfiguration(args []string) (schemas.LambdaInput, error) {
	if len(args) == 0 {
		config, err := calculator.LoadCalculatorConfig(calculator.CalculatorConfigFile)
		if err != nil {
			return schemas.LambdaInput{}, err
		}
		if !strings.EqualFold(strings.TrimSpace(config.Service), "LAMBDA") {
			return schemas.LambdaInput{}, fmt.Errorf("serviço inválido em %s: esperado LAMBDA, encontrado %q", calculator.CalculatorConfigFile, config.Service)
		}
		if len(config.CurrentResourceSettings) == 0 {
			return schemas.LambdaInput{}, fmt.Errorf("currentResourceSettings não pode estar vazio em %s", calculator.CalculatorConfigFile)
		}
		if err := validators.ValidateLambdaCurrentResourceSettings(config.CurrentResourceSettings); err != nil {
			return schemas.LambdaInput{}, err
		}

		var input schemas.LambdaInput
		if err := json.Unmarshal(config.CurrentResourceSettings, &input); err != nil {
			return schemas.LambdaInput{}, fmt.Errorf("interpretar currentResourceSettings do Lambda: %w", err)
		}
		input.Region = strings.TrimSpace(input.Region)
		if input.Region == "" {
			input.Region = validators.DEFAULT_REGION
		}
		input.Architecture, err = validators.NormalizeLambdaArchitecture(input.Architecture)
		if err != nil {
			return schemas.LambdaInput{}, err
		}
		return input, nil
	}

	if err := validators.ValidateLambdaArgs(args); err != nil {
		return schemas.LambdaInput{}, err
	}

	invocations, _ := strconv.ParseInt(strings.TrimSpace(args[0]), 10, 64)
	durationMs, _ := strconv.ParseFloat(strings.TrimSpace(args[1]), 64)
	memoryMB, _ := strconv.Atoi(strings.TrimSpace(args[2]))
	region := validators.DEFAULT_REGION
	if len(args) >= 4 {
		region = strings.TrimSpace(args[3])
	}
	architecture := validators.DEFAULT_LAMBDA_ARCHITECTURE
	if len(args) == 5 {
		architecture, _ = validators.NormalizeLambdaArchitecture(args[4])
	}
	return schemas.LambdaInput{
		Region:       region,
		Invocations:  invocations,
		DurationMs:   durationMs,
		MemoryMB:     memoryMB,
		Architecture: architecture,
	}, nil
}

func GetAWSLambdaEstimate(ctx context.Context, client lambdaPricingClient, input schemas.LambdaInput) (LambdaEstimate, error) {
	region := strings.TrimSpace(input.Region)
	if region == "" {
		region = validators.DEFAULT_REGION
	}
	architecture, err := validators.NormalizeLambdaArchitecture(input.Architecture)
	if err != nil {
		return LambdaEstimate{}, err
	}

	requestTiers, err := getAWSLambdaPriceTiers(ctx, client, region, "AWS-Lambda-Requests", "Requests")
	if err != nil {
		return LambdaEstimate{}, fmt.Errorf("consultar preço de invocações Lambda: %w", err)
	}
	durationGroup := "AWS-Lambda-Duration"
	if architecture == "arm64" {
		durationGroup = "AWS-Lambda-Duration-ARM"
	}
	durationTiers, err := getAWSLambdaPriceTiers(ctx, client, region, durationGroup, "Lambda-GB-Second")
	if err != nil {
		return LambdaEstimate{}, fmt.Errorf("consultar preço de duração Lambda: %w", err)
	}

	billedGBSeconds := float64(input.Invocations) * input.DurationMs / 1000 * float64(input.MemoryMB) / 1024
	requestCost, err := calculateLambdaTierCost(float64(input.Invocations), requestTiers)
	if err != nil {
		return LambdaEstimate{}, fmt.Errorf("calcular custo de invocações Lambda: %w", err)
	}
	durationCost, err := calculateLambdaTierCost(billedGBSeconds, durationTiers)
	if err != nil {
		return LambdaEstimate{}, fmt.Errorf("calcular custo de duração Lambda: %w", err)
	}
	return LambdaEstimate{
		RequestPricePerRequestUSD: requestTiers[0].price,
		DurationPricePerGBSecond:  durationTiers[0].price,
		BilledGBSeconds:           billedGBSeconds,
		RequestCostUSD:            requestCost,
		DurationCostUSD:           durationCost,
		TotalUSD:                  requestCost + durationCost,
	}, nil
}

func getAWSLambdaPriceTiers(ctx context.Context, client lambdaPricingClient, region, group, unit string) ([]lambdaPriceTier, error) {
	result, err := client.GetProducts(ctx, &pricing.GetProductsInput{
		ServiceCode: aws.String("AWSLambda"),
		Filters: []types.Filter{
			{Type: types.FilterTypeTermMatch, Field: aws.String("regionCode"), Value: aws.String(region)},
			{Type: types.FilterTypeTermMatch, Field: aws.String("group"), Value: aws.String(group)},
		},
		MaxResults: aws.Int32(100),
	})
	if err != nil {
		return nil, fmt.Errorf("consultar AWS Pricing: %w", err)
	}

	type priceDimension struct {
		Unit         string            `json:"unit"`
		BeginRange   string            `json:"beginRange"`
		PricePerUnit map[string]string `json:"pricePerUnit"`
	}
	tiersByRange := make(map[float64]float64)
	for _, price := range result.PriceList {
		var product struct {
			Terms struct {
				OnDemand map[string]struct {
					PriceDimensions map[string]priceDimension `json:"priceDimensions"`
				} `json:"OnDemand"`
			} `json:"terms"`
		}
		if err := json.Unmarshal([]byte(price), &product); err != nil {
			return nil, fmt.Errorf("interpretar resposta da AWS Pricing: %w", err)
		}
		for _, term := range product.Terms.OnDemand {
			for _, dimension := range term.PriceDimensions {
				if dimension.Unit != unit {
					continue
				}
				unitPrice, err := strconv.ParseFloat(dimension.PricePerUnit["USD"], 64)
				if err != nil {
					return nil, fmt.Errorf("converter tarifa Lambda para USD: %w", err)
				}
				if unitPrice <= 0 {
					continue
				}
				tierStart, err := strconv.ParseFloat(dimension.BeginRange, 64)
				if err != nil {
					return nil, fmt.Errorf("interpretar faixa de preço Lambda %q: %w", dimension.BeginRange, err)
				}
				tiersByRange[tierStart] = unitPrice
			}
		}
	}
	if len(tiersByRange) == 0 {
		return nil, fmt.Errorf("nenhum preço por %s encontrado para %s na região %s", unit, group, region)
	}
	tiers := make([]lambdaPriceTier, 0, len(tiersByRange))
	for beginRange, price := range tiersByRange {
		tiers = append(tiers, lambdaPriceTier{beginRange: beginRange, price: price})
	}
	sort.Slice(tiers, func(left, right int) bool {
		return tiers[left].beginRange < tiers[right].beginRange
	})
	return tiers, nil
}

func calculateLambdaTierCost(usage float64, tiers []lambdaPriceTier) (float64, error) {
	if usage < 0 || len(tiers) == 0 {
		return 0, fmt.Errorf("uso não negativo e pelo menos uma faixa de preço são necessários")
	}

	cost := 0.0
	usedUntil := 0.0
	for index, tier := range tiers {
		upperBound := usage
		if index+1 < len(tiers) && tiers[index+1].beginRange < upperBound {
			upperBound = tiers[index+1].beginRange
		}
		if upperBound > usedUntil {
			cost += (upperBound - usedUntil) * tier.price
			usedUntil = upperBound
		}
		if usedUntil >= usage {
			break
		}
	}
	if usedUntil < usage {
		cost += (usage - usedUntil) * tiers[len(tiers)-1].price
	}
	return cost, nil
}
