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

type ec2PricingClient interface {
	GetProducts(context.Context, *pricing.GetProductsInput, ...func(*pricing.Options)) (*pricing.GetProductsOutput, error)
}

func ResolveEC2Input(args []string) (string, float64, error) {
	input, err := ResolveEC2Configuration(args)
	if err != nil {
		return "", 0, err
	}
	return input.InstanceType, input.Hours, nil
}

func ResolveEC2Configuration(args []string) (schemas.EC2Input, error) {
	// Fluxo via comandos CLI
	if len(args) >= 2 && len(args) <= 5 {
		instanceType := strings.TrimSpace(args[0])
		if instanceType == "" {
			return schemas.EC2Input{}, fmt.Errorf("tipo da instância não pode estar vazio")
		}

		hours, err := strconv.ParseFloat(args[1], 64)
		if err != nil || hours < 0 {
			return schemas.EC2Input{}, fmt.Errorf("horas inválidas: %q", args[1])
		}
		region := validators.DEFAULT_REGION
		if len(args) >= 3 && strings.TrimSpace(args[2]) != "" {
			region = strings.TrimSpace(args[2])
		}
		operatingSystem := "Linux"
		if len(args) >= 4 {
			operatingSystem = strings.TrimSpace(args[3])
			if operatingSystem == "" {
				return schemas.EC2Input{}, fmt.Errorf("sistema operacional não pode estar vazio")
			}
		}
		tenancy := validators.DEFAULT_EC2_TENANCY
		if len(args) == 5 {
			var err error
			tenancy, err = validators.NormalizeEC2Tenancy(args[4])
			if err != nil {
				return schemas.EC2Input{}, err
			}
		}

		settings, err := json.Marshal(struct {
			Region          string `json:"region"`
			InstanceType    string `json:"instanceType"`
			OperatingSystem string `json:"operatingSystem"`
			Tenancy         string `json:"tenancy"`
		}{
			Region:          region,
			InstanceType:    instanceType,
			OperatingSystem: operatingSystem,
			Tenancy:         tenancy,
		})
		if err != nil {
			return schemas.EC2Input{}, fmt.Errorf("serializar configurações da instância: %w", err)
		}

		return schemas.EC2Input{
			InstanceType:            instanceType,
			Hours:                   hours,
			Region:                  region,
			OperatingSystem:         operatingSystem,
			Tenancy:                 tenancy,
			CurrentResourceSettings: settings,
		}, nil
	}

	if len(args) == 1 {
		return schemas.EC2Input{}, fmt.Errorf("informe o tipo da instância e as horas, ou nenhum argumento para usar %s", calculator.CalculatorConfigFile)
	}

	// Fluxo via leitura do CALCULATOR.json
	config, err := calculator.LoadCalculatorConfig(calculator.CalculatorConfigFile)
	if err != nil {
		return schemas.EC2Input{}, err
	}

	if !strings.EqualFold(strings.TrimSpace(config.Service), "EC2") {
		return schemas.EC2Input{}, fmt.Errorf("serviço inválido em %s: esperado EC2, encontrado %q", calculator.CalculatorConfigFile, config.Service)
	}
	if len(config.CurrentResourceSettings) == 0 {
		return schemas.EC2Input{}, fmt.Errorf("currentResourceSettings não pode estar vazio em %s", calculator.CalculatorConfigFile)
	}

	var resourceSettings struct {
		Region          string `json:"region"`
		InstanceType    string `json:"instanceType"`
		OperatingSystem string `json:"operatingSystem"`
		Tenancy         string `json:"tenancy"`
	}
	if err := json.Unmarshal(config.CurrentResourceSettings, &resourceSettings); err != nil {
		return schemas.EC2Input{}, fmt.Errorf("interpretar currentResourceSettings em %s: %w", calculator.CalculatorConfigFile, err)
	}

	instanceType := strings.TrimSpace(resourceSettings.InstanceType)
	if instanceType == "" {
		return schemas.EC2Input{}, fmt.Errorf("currentResourceSettings.instanceType não pode estar vazio em %s", calculator.CalculatorConfigFile)
	}
	region := strings.TrimSpace(resourceSettings.Region)
	if region == "" {
		region = validators.DEFAULT_REGION
	}
	if config.AnalysisPeriodHours < 0 {
		return schemas.EC2Input{}, fmt.Errorf("analysisPeriodHours inválido em %s: deve ser maior ou igual a zero", calculator.CalculatorConfigFile)
	}
	tenancy, err := validators.NormalizeEC2Tenancy(resourceSettings.Tenancy)
	if err != nil {
		return schemas.EC2Input{}, fmt.Errorf("currentResourceSettings.tenancy em %s: %w", calculator.CalculatorConfigFile, err)
	}

	return schemas.EC2Input{
		InstanceType:            instanceType,
		Hours:                   config.AnalysisPeriodHours,
		Region:                  region,
		OperatingSystem:         strings.TrimSpace(resourceSettings.OperatingSystem),
		Tenancy:                 tenancy,
		CurrentResourceSettings: config.CurrentResourceSettings,
	}, nil
}

func GetAWSEC2HourlyRate(client ec2PricingClient, instanceType, region, operatingSystem, tenancy string) (float64, string, error) {
	tenancy, err := validators.NormalizeEC2Tenancy(tenancy)
	if err != nil {
		return 0, "", err
	}

	output, err := client.GetProducts(context.Background(), &pricing.GetProductsInput{
		ServiceCode: aws.String("AmazonEC2"),
		Filters: []types.Filter{
			{Type: types.FilterTypeTermMatch, Field: aws.String("instanceType"), Value: aws.String(instanceType)},
			{Type: types.FilterTypeTermMatch, Field: aws.String("regionCode"), Value: aws.String(region)},
			{Type: types.FilterTypeTermMatch, Field: aws.String("operatingSystem"), Value: aws.String(operatingSystem)},
			{Type: types.FilterTypeTermMatch, Field: aws.String("tenancy"), Value: aws.String(tenancy)},
			{Type: types.FilterTypeTermMatch, Field: aws.String("preInstalledSw"), Value: aws.String("NA")},
			{Type: types.FilterTypeTermMatch, Field: aws.String("capacitystatus"), Value: aws.String("Used")},
		},
		MaxResults: aws.Int32(100),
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
				if hourlyRate <= 0 {
					continue
				}

				return hourlyRate, result.Product.SKU, nil
			}
		}
	}

	return 0, "", fmt.Errorf("nenhum preço por hora encontrado para %q", instanceType)
}
