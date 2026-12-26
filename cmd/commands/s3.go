package commands

import (
	"fmt"
	"github.com/spf13/cobra"

	"github.com/TechAbraao/cost-engine/internal/services"
)

func NewS3Command() *cobra.Command {
	return &cobra.Command{
		Use:   "s3 [storage-class] [put-requests] [get-requests]",
		Short: "Calcula o Armazenamento de Objetos no S3",
		Args:  cobra.RangeArgs(0, 3), // Aqui define a quantidade de argumentos 
		RunE: func(cmd *cobra.Command, args []string) error {
			
			_, error := services.ResolveS3Configuration(args)
			if error != nil {
				return fmt.Errorf("Erro genérico nao definido") 
			}

			return nil
		},
	}
}
