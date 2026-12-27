package services

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/TechAbraao/cost-engine/internal/schemas"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/pricing"
	"github.com/aws/aws-sdk-go-v2/service/pricing/types"
)

type ec2PricingClient interface {
	GetProducts(context.Context, *pricing.GetProductsInput, ...func(*pricing.Options)) (*pricing.GetProductsOutput, error)
}

func GetAWSEC2HourlyRate(client ec2PricingClient, instanceType, region, operatingSystem string) (float64, string, error) {
	output, err := client.GetProducts(context.Background(), &pricing.GetProductsInput{
		ServiceCode: aws.String("AmazonEC2"),
		Filters: []types.Filter{
			{Type: types.FilterTypeTermMatch, Field: aws.String("instanceType"), Value: aws.String(instanceType)},
			{Type: types.FilterTypeTermMatch, Field: aws.String("regionCode"), Value: aws.String(region)},
			{Type: types.FilterTypeTermMatch, Field: aws.String("operatingSystem"), Value: aws.String(operatingSystem)},
		},
		MaxResults: aws.Int32(10),
	})
	if err != nil {
		return 0, "", fmt.Errorf("consultar preço da AWS: %w", err)
	}

	for _, price := range output.PriceList {
		var result schemas.EC2Terms
		if err := json.Unmarshal([]byte(price), &result); err != nil {
			return 0, "", fmt.Errorf("interpretar preço da AWS: %w", err)
		}

		for _, term := range result.Terms.OnDemand {
			for _, dimension := range term.PriceDimensions {
				if dimension.Unit != "Hrs" {
					continue
				}

				hourlyRate, err := strconv.ParseFloat(dimension.PricePerUnit.USD, 64)
				if err != nil {
					return 0, "", fmt.Errorf("converter preço por hora: %w", err)
				}

				return hourlyRate, result.Product.SKU, nil
			}
		}
	}

	return 0, "", fmt.Errorf("nenhum preço por hora encontrado para %q", instanceType)
}
