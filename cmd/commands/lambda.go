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

func NewLambdaCommand() *cobra.Command {
	var invocations, durationMs, memoryMB, region, architecture string
	command := &cobra.Command{
		Use:   "lambda [invocations] [duration-ms] [memory-mb] [region] [architecture]",
		Short: "Estima o custo de execuções AWS Lambda",
		Args:  cobra.RangeArgs(0, 5),
		RunE: func(cmd *cobra.Command, args []string) error {
			flagsChanged := hasChangedFlag(cmd, "invocations", "duration-ms", "memory-mb", "region", "architecture")
			if flagsChanged && len(args) > 0 {
				return fmt.Errorf("use flags ou argumentos posicionais, não ambos")
			}
			if flagsChanged {
				if !cmd.Flags().Changed("invocations") || !cmd.Flags().Changed("duration-ms") || !cmd.Flags().Changed("memory-mb") {
					return fmt.Errorf("informe --invocations, --duration-ms e --memory-mb para estimar o custo Lambda")
				}
				args = []string{invocations, durationMs, memoryMB}
				if cmd.Flags().Changed("region") || cmd.Flags().Changed("architecture") {
					if cmd.Flags().Changed("region") {
						args = append(args, region)
					} else {
						args = append(args, validators.DEFAULT_REGION)
					}
				}
				if cmd.Flags().Changed("architecture") {
					args = append(args, architecture)
				}
			}

			input, err := services.ResolveLambdaConfiguration(args)
			if err != nil {
				return err
			}
			estimate, err := services.GetAWSLambdaEstimate(cmd.Context(), provider.GetPricingClient(), input)
			if err != nil {
				return err
			}
			status, totalBRL := calculator.USDToBRL(calculator.NewClient(), estimate.TotalUSD)
			if status != 200 {
				return fmt.Errorf("converter estimativa de USD para BRL: status HTTP %.0f", status)
			}
			settingsJSON, err := output.FormatLambdaConfiguration(input)
			if err != nil {
				return fmt.Errorf("formatar configuração Lambda: %w", err)
			}

			fmt.Println()
			fmt.Println("  LAMBDA | ESTIMATIVA DE CUSTO")
			fmt.Println("----------------------------------------")
			fmt.Println("  CONFIGURAÇÃO UTILIZADA")
			fmt.Printf("  %s\n", strings.ReplaceAll(string(settingsJSON), "\n", "\n  "))
			fmt.Println("----------------------------------------")
			fmt.Println("  PREÇOS")
			fmt.Printf("  %-25s %d\n", "> Invocações:", input.Invocations)
			fmt.Printf("  %-25s %.3f GB-s\n", "> Computação faturável:", estimate.BilledGBSeconds)
			fmt.Printf("  %-25s US$ %.10f\n", "> Preço por invocação:", estimate.RequestPricePerRequestUSD)
			fmt.Printf("  %-25s US$ %.10f\n", "> Preço por GB-segundo:", estimate.DurationPricePerGBSecond)
			fmt.Println("----------------------------------------")
			fmt.Println("  CUSTO ESTIMADO")
			fmt.Printf("  %-25s US$ %.6f\n", "> Invocações:", estimate.RequestCostUSD)
			fmt.Printf("  %-25s US$ %.6f\n", "> Duração:", estimate.DurationCostUSD)
			fmt.Printf("  %-25s US$ %.6f\n", "> Total em USD:", estimate.TotalUSD)
			fmt.Printf("  %-25s R$ %.6f\n", "> Total em BRL:", totalBRL)
			fmt.Println("  Não inclui free tier nem provisioned concurrency.")
			fmt.Println()
			return nil
		},
	}
	command.Flags().StringVar(&invocations, "invocations", "", "Quantidade de invocações no período")
	command.Flags().StringVar(&durationMs, "duration-ms", "", "Duração média faturável por invocação, em milissegundos")
	command.Flags().StringVar(&memoryMB, "memory-mb", "", "Memória configurada para a função, entre 128 e 10240 MB")
	command.Flags().StringVar(&region, "region", "", "Região AWS do recurso")
	command.Flags().StringVar(&architecture, "architecture", "", "Arquitetura Lambda: x86_64 ou arm64")
	return command
}
