package commands

import (
	"fmt"
	"strings"

	"github.com/TechAbraao/cost-engine/internal/calculator"
	"github.com/TechAbraao/cost-engine/internal/output"
	"github.com/TechAbraao/cost-engine/internal/provider"
	"github.com/spf13/cobra"

	"github.com/TechAbraao/cost-engine/internal/services"
)

func NewS3Command() *cobra.Command {
	var storageClass, putRequests, getRequests, region string
	command := &cobra.Command{
		Use:   "s3 [storage-class] [put-requests] [get-requests] [region]",
		Short: "Estima o custo de requisições no S3",
		Args:  cobra.RangeArgs(0, 4),
		RunE: func(cmd *cobra.Command, args []string) error {
			flagNames := []string{"storage-class", "put-requests", "get-requests", "region"}
			flagsChanged := hasChangedFlag(cmd, flagNames...)
			if flagsChanged && len(args) > 0 {
				return fmt.Errorf("use flags ou argumentos posicionais, não ambos")
			}
			if flagsChanged {
				if !cmd.Flags().Changed("storage-class") ||
					!cmd.Flags().Changed("put-requests") ||
					!cmd.Flags().Changed("get-requests") {
					return fmt.Errorf("informe --storage-class, --put-requests e --get-requests para estimar as requisições S3")
				}
				args = []string{storageClass, putRequests, getRequests}
				if cmd.Flags().Changed("region") {
					args = append(args, region)
				}
			}

			input, err := services.ResolveS3Configuration(args)
			if err != nil {
				return err
			}

			estimate, err := services.GetAWSS3RequestEstimate(cmd.Context(), provider.GetPricingClient(), input)
			if err != nil {
				return err
			}

			status, totalBRL := calculator.USDToBRL(calculator.NewClient(), estimate.TotalUSD)
			if status != 200 {
				return fmt.Errorf("converter estimativa de USD para BRL: status HTTP %.0f", status)
			}
			settingsJSON, err := output.FormatS3Configuration(input)
			if err != nil {
				return fmt.Errorf("formatar configuração S3: %w", err)
			}

			fmt.Println()
			fmt.Println("  S3 | ESTIMATIVA DE CUSTO DE REQUISIÇÕES")
			fmt.Println("----------------------------------------")
			fmt.Println("  CONFIGURAÇÃO UTILIZADA")
			fmt.Printf("  %s\n", strings.ReplaceAll(string(settingsJSON), "\n", "\n  "))
			fmt.Println("----------------------------------------")
			fmt.Println("  PREÇOS")
			fmt.Printf("  %-25s %d (US$ %.10f cada)\n", "> Requisições PUT:", input.PutRequests, estimate.PutPricePerRequestUSD)
			fmt.Printf("  %-25s %d (US$ %.10f cada)\n", "> Requisições GET:", input.GetRequests, estimate.GetPricePerRequestUSD)
			fmt.Println("----------------------------------------")
			fmt.Println("  CUSTO ESTIMADO DAS REQUISIÇÕES")
			fmt.Printf("  %-25s US$ %.6f\n", "> PUT:", estimate.PutTotalUSD)
			fmt.Printf("  %-25s US$ %.6f\n", "> GET:", estimate.GetTotalUSD)
			fmt.Printf("  %-25s US$ %.6f\n", "> Total em USD:", estimate.TotalUSD)
			fmt.Printf("  %-25s R$ %.6f\n", "> Total em BRL:", totalBRL)
			fmt.Println("  Não inclui armazenamento, recuperação ou transferência de dados.")
			fmt.Println()
			return nil
		},
	}
	command.Flags().StringVar(&storageClass, "storage-class", "", "Classe de armazenamento S3")
	command.Flags().StringVar(&putRequests, "put-requests", "", "Quantidade de requisições PUT")
	command.Flags().StringVar(&getRequests, "get-requests", "", "Quantidade de requisições GET")
	command.Flags().StringVar(&region, "region", "", "Região AWS do recurso")
	return command
}
