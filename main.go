package main

import (
	"github.com/TechAbraao/cost-engine/cmd"
)

func main() {
	cmd.RegisterCommands(cmd.RootCmd)
	cmd.Execute()
}
