package commands


import (
	"github.com/spf13/cobra"
)

func NewS3Command() *cobra.Command {
	return &cobra.Command{
		Use:   "s3 [bucket-type] [hours]",
		Short: "Calcula o Armazenamento de Objetos no S3",
		Args:  cobra.RangeArgs(0, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			

			return nil
		},
	}
}
