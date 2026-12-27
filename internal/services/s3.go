package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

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

	return schemas.S3Input{
		Region:       validators.DEFAULT_REGION,
		StorageClass: strings.ToUpper(strings.TrimSpace(args[0])),
		PutRequests:  putRequests,
		GetRequests:  getRequests,
	}, nil
}

func GetAWSS3RequestEstimate(ctx context.Context, client s3PricingClient, input schemas.S3Input) (S3RequestEstimate, error) {
	location, ok := map[string]string{
		"us-east-1": "US East (N. Virginia)",
	}[input.Region]
	if !ok {
		return S3RequestEstimate{}, fmt.Errorf("região sem mapeamento de pricing do S3: %q", input.Region)
	}

	putPrice, err := getAWSS3RequestPrice(ctx, client, location, "S3-API-Tier1", "Requests-Tier1")
	if err != nil {
		return S3RequestEstimate{}, fmt.Errorf("consultar preço de requisições PUT: %w", err)
	}
	getPrice, err := getAWSS3RequestPrice(ctx, client, location, "S3-API-Tier2", "Requests-Tier2")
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

func getAWSS3RequestPrice(ctx context.Context, client s3PricingClient, location, group, usageType string) (float64, error) {
	output, err := client.GetProducts(ctx, &pricing.GetProductsInput{
		ServiceCode: aws.String("AmazonS3"),
		Filters: []types.Filter{
			{Type: types.FilterTypeTermMatch, Field: aws.String("location"), Value: aws.String(location)},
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

	return 0, fmt.Errorf("nenhum preço por requisição encontrado para %s em %s", group, location)
}
