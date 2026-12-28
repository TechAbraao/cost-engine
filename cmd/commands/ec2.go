package commands

import (
	"fmt"
	"strings"

	"github.com/TechAbraao/cost-engine/internal/calculator"
	"github.com/TechAbraao/cost-engine/internal/output"
	"github.com/TechAbraao/cost-engine/internal/provider"
	"github.com/TechAbraao/cost-engine/internal/services"
	"github.com/TechAbraao/cost-engine/internal/validators"
	"github.com/spf13/cobra"
)

func NewEC2Command() *cobra.Command {
	var instanceType, hours, region, operatingSystem, tenancy string
	command := &cobra.Command{
		Use:   "ec2 [instance-type] [hours] [region] [operating-system] [tenancy]",
		Short: "Calcula o custo de uma instância EC2",
		Args:  cobra.RangeArgs(0, 5),
		RunE: func(cmd *cobra.Command, args []string) error {
			flagsChanged := hasChangedFlag(cmd, "instance-type", "hours", "region", "operating-system", "tenancy")
			if flagsChanged && len(args) > 0 {
				return fmt.Errorf("use flags ou argumentos posicionais, não ambos")
			}

			if flagsChanged {
				if !cmd.Flags().Changed("instance-type") || !cmd.Flags().Changed("hours") {
					return fmt.Errorf("informe --instance-type e --hours para calcular o custo EC2")
				}
				args = []string{instanceType, hours}
				if cmd.Flags().Changed("region") || cmd.Flags().Changed("operating-system") || cmd.Flags().Changed("tenancy") {
					args = append(args, region)
				}
				if cmd.Flags().Changed("operating-system") || cmd.Flags().Changed("tenancy") {
					if !cmd.Flags().Changed("operating-system") {
						operatingSystem = "Linux"
					}
					args = append(args, operatingSystem)
				}
				if cmd.Flags().Changed("tenancy") {
					args = append(args, tenancy)
				}
			}

			input, err := services.ResolveEC2Configuration(args)
			if err != nil {
				return err
			}

			if err := validators.ValidateCurrentResourceSettings("EC2", input.CurrentResourceSettings); err != nil {
				return err
			}

			hourlyRate, sku, err := services.GetAWSEC2HourlyRate(
				provider.GetPricingClient(),
				input.InstanceType,
				input.Region,
				input.OperatingSystem,
				input.Tenancy,
			)
			if err != nil {
				return err
			}

			estimateCost := hourlyRate * input.Hours
			newHttpClient := calculator.NewClient()
			_, estimatedCostInBRL := calculator.USDToBRL(newHttpClient, estimateCost)
			settingsJSON, err := output.FormatEC2Configuration(input)
			if err != nil {
				return fmt.Errorf("formatar configuração EC2: %w", err)
			}

			fmt.Println()
			fmt.Println("  EC2 | ESTIMATIVA DE CUSTO")
			fmt.Println("----------------------------------------")
			fmt.Println("  CONFIGURAÇÃO UTILIZADA")
			fmt.Printf("  %s\n", strings.ReplaceAll(string(settingsJSON), "\n", "\n  "))
			fmt.Println("----------------------------------------")
			fmt.Println("  PREÇOS")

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
	command.Flags().StringVar(&instanceType, "instance-type", "", "Tipo da instância EC2")
	command.Flags().StringVar(&hours, "hours", "", "Horas de uso")
	command.Flags().StringVar(&region, "region", "", "Região AWS do recurso")
	command.Flags().StringVar(&operatingSystem, "operating-system", "", "Sistema operacional")
	command.Flags().StringVar(&tenancy, "tenancy", "", "Tenancy da instância: Shared, Dedicated ou Host")
	return command
}

func hasChangedFlag(cmd *cobra.Command, names ...string) bool {
	for _, name := range names {
		if cmd.Flags().Changed(name) {
			return true
		}
	}
	return false
}
