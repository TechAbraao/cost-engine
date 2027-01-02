package commands

import (
	"fmt"
	"strings"

	"github.com/TechAbraao/cost-engine/internal/calculator"
	"github.com/TechAbraao/cost-engine/internal/output"
	"github.com/TechAbraao/cost-engine/internal/provider"
	"github.com/TechAbraao/cost-engine/internal/services"
	"github.com/spf13/cobra"
)

func NewGlueCommand() *cobra.Command {
	var workerType, numberOfWorkers, runs, averageDurationMinutes, region string
	command := &cobra.Command{
		Use:   "glue [worker-type] [number-of-workers] [runs] [average-duration-minutes] [region]",
		Short: "Estima o custo de jobs ETL do AWS Glue",
		Args:  cobra.RangeArgs(0, 5),
		RunE: func(cmd *cobra.Command, args []string) error {
			flagNames := []string{"worker-type", "number-of-workers", "runs", "average-duration-minutes", "region"}
			flagsChanged := hasChangedFlag(cmd, flagNames...)
			if flagsChanged && len(args) > 0 {
				return fmt.Errorf("use flags ou argumentos posicionais, não ambos")
			}
			if flagsChanged {
				if !cmd.Flags().Changed("worker-type") || !cmd.Flags().Changed("number-of-workers") || !cmd.Flags().Changed("runs") || !cmd.Flags().Changed("average-duration-minutes") {
					return fmt.Errorf("informe --worker-type, --number-of-workers, --runs e --average-duration-minutes para estimar o custo Glue")
				}
				args = []string{workerType, numberOfWorkers, runs, averageDurationMinutes}
				if cmd.Flags().Changed("region") {
					args = append(args, region)
				}
			}

			input, err := services.ResolveGlueConfiguration(args)
			if err != nil {
				return err
			}
			estimate, err := services.GetAWSGlueEstimate(cmd.Context(), provider.GetPricingClient(), input)
			if err != nil {
				return err
			}
			status, totalBRL := calculator.USDToBRL(calculator.NewClient(), estimate.TotalUSD)
			if status != 200 {
				return fmt.Errorf("converter estimativa de USD para BRL: status HTTP %.0f", status)
			}
			settingsJSON, err := output.FormatGlueConfiguration(input)
			if err != nil {
				return fmt.Errorf("formatar configuração Glue: %w", err)
			}

			fmt.Println()
			fmt.Println("  GLUE | ESTIMATIVA DE CUSTO DE JOB ETL")
			fmt.Println("----------------------------------------")
			fmt.Println("  CONFIGURAÇÃO UTILIZADA")
			fmt.Printf("  %s\n", strings.ReplaceAll(string(settingsJSON), "\n", "\n  "))
			fmt.Println("----------------------------------------")
			fmt.Println("  PREÇOS")
			fmt.Printf("  %-30s %.3f DPU (%.3f por worker)\n", "> Capacidade provisionada:", estimate.TotalDPU, estimate.WorkerDPU)
			fmt.Printf("  %-30s %.3f DPU-h\n", "> Uso faturável:", estimate.TotalDPUHours)
			fmt.Printf("  %-30s US$ %.10f por DPU-h\n", "> Preço por DPU-h:", estimate.PricePerDPUHourUSD)
			fmt.Println("----------------------------------------")
			fmt.Println("  CUSTO ESTIMADO")
			fmt.Printf("  %-30s US$ %.6f\n", "> Total em USD:", estimate.TotalUSD)
			fmt.Printf("  %-30s R$ %.6f\n", "> Total em BRL:", totalBRL)
			fmt.Println("  Considera apenas execução ETL Spark On-Demand; não inclui crawlers ou Data Catalog.")
			fmt.Println()
			return nil
		},
	}
	command.Flags().StringVar(&workerType, "worker-type", "", "Tipo de worker Spark do Glue, por exemplo G.1X")
	command.Flags().StringVar(&numberOfWorkers, "number-of-workers", "", "Quantidade de workers por execução")
	command.Flags().StringVar(&runs, "runs", "", "Quantidade de execuções no período")
	command.Flags().StringVar(&averageDurationMinutes, "average-duration-minutes", "", "Duração média de cada execução, em minutos")
	command.Flags().StringVar(&region, "region", "", "Região AWS do recurso")
	return command
}
