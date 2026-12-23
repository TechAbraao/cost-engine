package commands

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/TechAbraao/cost-engine/internal/calculator"
	"github.com/TechAbraao/cost-engine/internal/provider"
	"github.com/TechAbraao/cost-engine/internal/services"
	"github.com/spf13/cobra"
)

func NewEC2Command() *cobra.Command {
	return &cobra.Command{
		Use:   "ec2 [instance-type] [hours]",
		Short: "Calcula o custo de uma instância EC2",
		Args:  cobra.RangeArgs(0, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			instanceType, hours, err := ResolveEC2Input(args)
			if err != nil {
				return err
			}

			hourlyRate, sku, err := services.GetAWSEC2HourlyRate(
				provider.GetPricingClient(),
				instanceType,
			)
			if err != nil {
				return err
			}

			var estimateCost float64 = (hourlyRate * hours)
			newHttpClient := calculator.NewClient()
			_, estimatedCostInDollar := calculator.USDToBRL(newHttpClient, estimateCost)

			fmt.Println()
			fmt.Println("*==================================*")
			fmt.Println("*         COST ENGINE           *")
			fmt.Println("*==================================*")
			fmt.Println()
			fmt.Printf("* Instância: %s\n", instanceType)
			fmt.Printf("* SKU: %s\n", sku)
			fmt.Printf("* Tempo utilizado: %.2f horas\n", hours)
			fmt.Printf("* Taxa: US$ %.6f por hora\n", hourlyRate)
			fmt.Println()
			fmt.Println("--------------------------------")
			fmt.Println()
			fmt.Printf("* Custo estimado em USD: US$ %.6f\n", hourlyRate*hours)
			fmt.Printf("* Custo estimado em BRL: R$ %.6f\n", estimatedCostInDollar)
			fmt.Println()
			return nil
		},
	}
}

func ResolveEC2Input(args []string) (string, float64, error) {
	if len(args) == 2 {
		instanceType := strings.TrimSpace(args[0])
		if instanceType == "" {
			return "", 0, fmt.Errorf("tipo da instância não pode estar vazio")
		}

		hours, err := strconv.ParseFloat(args[1], 64)
		if err != nil || hours < 0 {
			return "", 0, fmt.Errorf("horas inválidas: %q", args[1])
		}

		return instanceType, hours, nil
	}

	if len(args) == 1 {
		return "", 0, fmt.Errorf("informe o tipo da instância e as horas, ou nenhum argumento para usar CALCULATOR.json")
	}

	config, err := calculator.LoadCalculatorConfig(calculator.CalculatorConfigFile)
	if err != nil {
		return "", 0, err
	}

	if !strings.EqualFold(strings.TrimSpace(config.Service), "EC2") {
		return "", 0, fmt.Errorf("serviço inválido em %s: esperado EC2, encontrado %q", calculator.CalculatorConfigFile, config.Service)
	}

	instanceType := strings.TrimSpace(config.CurrentResourceSettings.InstanceType)
	if instanceType == "" {
		return "", 0, fmt.Errorf("currentResourceSettings.instanceType não pode estar vazio em %s", calculator.CalculatorConfigFile)
	}

	if config.AnalysisPeriodHours < 0 {
		return "", 0, fmt.Errorf("analysisPeriodHours inválido em %s: deve ser maior ou igual a zero", calculator.CalculatorConfigFile)
	}

	return instanceType, config.AnalysisPeriodHours, nil
}

func RegisterCommands(root *cobra.Command) {
	root.AddCommand(NewEC2Command())
}
