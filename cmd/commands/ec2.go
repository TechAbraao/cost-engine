package commands

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/TechAbraao/cost-engine/internal/calculator"
	"github.com/TechAbraao/cost-engine/internal/provider"
	"github.com/TechAbraao/cost-engine/internal/services"
	"github.com/TechAbraao/cost-engine/internal/validators"
	"github.com/spf13/cobra"
)

func NewEC2Command() *cobra.Command {
	return &cobra.Command{
		Use:   "ec2 [instance-type] [hours] [region] [operating-system]",
		Short: "Calcula o custo de uma instância EC2",
		Args:  cobra.RangeArgs(0, 4),
		RunE: func(cmd *cobra.Command, args []string) error {

			argsLength := len(args)

			fmt.Println("Tamanho dos Argumentos: ", argsLength)

			input, err := services.ResolveEC2Configuration(args)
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
			fmt.Printf("  %-20s %s\n", "> Região:", input.Region)

			// Vai mostrar as configurações do recurso caso o fluxo seja apenas via CALCULATOR.json
			if (argsLength == 0) {
				fmt.Println("  > Configurações:")
				fmt.Printf("  %s\n", strings.ReplaceAll(string(settingsJSON), "\n", "\n  "))
			}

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
