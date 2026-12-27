package commands

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/TechAbraao/cost-engine/internal/calculator"
	"github.com/TechAbraao/cost-engine/internal/provider"
	"github.com/TechAbraao/cost-engine/internal/services"
	"github.com/TechAbraao/cost-engine/internal/validators"
	"github.com/spf13/cobra"
)

func NewEC2Command() *cobra.Command {
	return &cobra.Command{
		Use:   "ec2 [instance-type] [hours] [region]",
		Short: "Calcula o custo de uma instância EC2",
		Args:  cobra.RangeArgs(0, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			input, err := ResolveEC2Configuration(args)
			if err != nil {
				return err
			}

			settingsJSON, err := json.MarshalIndent(input.CurrentResourceSettings, "", "  ")
			if err != nil {
				return fmt.Errorf("formatar configurações do recurso: %w", err)
			}

			if err := validators.ValidateCurrentResourceSettings("EC2", settingsJSON); err != nil {
				return err
			}

			hourlyRate, sku, err := services.GetAWSEC2HourlyRate(
				provider.GetPricingClient(),
				input.InstanceType,
				input.Region,
				input.OperatingSystem,
			)
			if err != nil {
				return err
			}

			estimateCost := hourlyRate * input.Hours
			newHttpClient := calculator.NewClient()
			_, estimatedCostInBRL := calculator.USDToBRL(newHttpClient, estimateCost)

			fmt.Println()
			fmt.Println("  EC2 | ESTIMATIVA DE CUSTO")
			fmt.Println("----------------------------------------")
			fmt.Println("  RECURSO")
			fmt.Printf("  %-20s %s\n", "> Região configurada:", input.Region)
			fmt.Println("  > Configurações:")
			fmt.Printf("  %s\n", strings.ReplaceAll(string(settingsJSON), "\n", "\n  "))
			fmt.Printf("  %-20s %s\n", "> SKU:", sku)
			fmt.Printf("  %-20s %.2f horas\n", "> Tempo utilizado:", input.Hours)
			fmt.Printf("  %-20s US$ %.6f\n", "> Custo por hora:", hourlyRate)
			fmt.Println("----------------------------------------")
			fmt.Println("  CUSTO ESTIMADO")
			fmt.Printf("  %-20s US$ %.6f\n", "> Total em USD:", estimateCost)
			fmt.Printf("  %-20s R$ %.6f\n", "> Total em BRL:", estimatedCostInBRL)
			fmt.Println()
			return nil
		},
	}
}

func ResolveEC2Input(args []string) (string, float64, error) {
	input, err := ResolveEC2Configuration(args)
	if err != nil {
		return "", 0, err
	}
	return input.InstanceType, input.Hours, nil
}

type EC2Input struct {
	InstanceType            string
	Hours                   float64
	Region                  string
	OperatingSystem         string
	CurrentResourceSettings json.RawMessage
}

func ResolveEC2Configuration(args []string) (EC2Input, error) {
	if len(args) == 2 || len(args) == 3 {
		instanceType := strings.TrimSpace(args[0])
		if instanceType == "" {
			return EC2Input{}, fmt.Errorf("tipo da instância não pode estar vazio")
		}

		hours, err := strconv.ParseFloat(args[1], 64)
		if err != nil || hours < 0 {
			return EC2Input{}, fmt.Errorf("horas inválidas: %q", args[1])
		}
		region := validators.DEFAULT_REGION
		if len(args) == 3 && strings.TrimSpace(args[2]) != "" {
			region = strings.TrimSpace(args[2])
		}
		operatingSystem := "Linux"

		settings, err := json.Marshal(struct {
			Region          string `json:"region"`
			InstanceType    string `json:"instanceType"`
			OperatingSystem string `json:"operatingSystem"`
		}{
			Region:          region,
			InstanceType:    instanceType,
			OperatingSystem: operatingSystem,
		})
		if err != nil {
			return EC2Input{}, fmt.Errorf("serializar configurações da instância: %w", err)
		}

		return EC2Input{
			InstanceType:            instanceType,
			Hours:                   hours,
			Region:                  region,
			OperatingSystem:         operatingSystem,
			CurrentResourceSettings: settings,
		}, nil
	}

	if len(args) == 1 {
		return EC2Input{}, fmt.Errorf("informe o tipo da instância e as horas, ou nenhum argumento para usar %s", calculator.CalculatorConfigFile)
	}

	config, err := calculator.LoadCalculatorConfig(calculator.CalculatorConfigFile)
	if err != nil {
		return EC2Input{}, err
	}

	if !strings.EqualFold(strings.TrimSpace(config.Service), "EC2") {
		return EC2Input{}, fmt.Errorf("serviço inválido em %s: esperado EC2, encontrado %q", calculator.CalculatorConfigFile, config.Service)
	}

	if len(config.CurrentResourceSettings) == 0 {
		return EC2Input{}, fmt.Errorf("currentResourceSettings não pode estar vazio em %s", calculator.CalculatorConfigFile)
	}

	var resourceSettings struct {
		Region          string `json:"region"`
		InstanceType    string `json:"instanceType"`
		OperatingSystem string `json:"operatingSystem"`
	}
	if err := json.Unmarshal(config.CurrentResourceSettings, &resourceSettings); err != nil {
		return EC2Input{}, fmt.Errorf("interpretar currentResourceSettings em %s: %w", calculator.CalculatorConfigFile, err)
	}

	instanceType := strings.TrimSpace(resourceSettings.InstanceType)
	if instanceType == "" {
		return EC2Input{}, fmt.Errorf("currentResourceSettings.instanceType não pode estar vazio em %s", calculator.CalculatorConfigFile)
	}
	region := strings.TrimSpace(resourceSettings.Region)
	if region == "" {
		region = validators.DEFAULT_REGION
	}

	if config.AnalysisPeriodHours < 0 {
		return EC2Input{}, fmt.Errorf("analysisPeriodHours inválido em %s: deve ser maior ou igual a zero", calculator.CalculatorConfigFile)
	}

	return EC2Input{
		InstanceType:            instanceType,
		Hours:                   config.AnalysisPeriodHours,
		Region:                  region,
		OperatingSystem:         strings.TrimSpace(resourceSettings.OperatingSystem),
		CurrentResourceSettings: config.CurrentResourceSettings,
	}, nil
}
