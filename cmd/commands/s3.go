package commands

import (
	"fmt"

	"github.com/TechAbraao/cost-engine/internal/calculator"
	"github.com/TechAbraao/cost-engine/internal/provider"
	"github.com/spf13/cobra"

	"github.com/TechAbraao/cost-engine/internal/services"
)

func NewS3Command() *cobra.Command {
	return &cobra.Command{
		Use:   "s3 [storage-class] [put-requests] [get-requests] [region]",
		Short: "Estima o custo de requisições no S3",
		Args:  cobra.RangeArgs(0, 4),
		RunE: func(cmd *cobra.Command, args []string) error {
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

			fmt.Println()
			fmt.Println("  S3 | ESTIMATIVA DE CUSTO DE REQUISIÇÕES")
			fmt.Println("----------------------------------------")
			fmt.Printf("  %-25s %s\n", "> Região:", input.Region)
			fmt.Printf("  %-25s %s\n", "> Classe de armazenamento:", input.StorageClass)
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
}
