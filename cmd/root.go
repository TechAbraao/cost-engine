package cmd

import (
	"fmt"
	"os"

	"github.com/TechAbraao/cost-engine/cmd/commands"
	"github.com/spf13/cobra"
)

// Registra os Comandos pra serem utilizados no CLI
func RegisterCommands(root *cobra.Command) {
	root.AddCommand(commands.NewEC2Command())
	root.AddCommand(commands.NewS3Command())
	root.AddCommand(commands.NewLambdaCommand())
	root.AddCommand(commands.NewGlueCommand())
}

var RootCmd = &cobra.Command{
	Use:           "cost-engine",
	Short:         "Cost Engine",
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() {
	if err := RootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
