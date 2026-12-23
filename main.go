package main

import (
	"github.com/TechAbraao/cost-engine/cmd"
	"github.com/TechAbraao/cost-engine/cmd/commands"
)

func main() {
	commands.RegisterCommands(cmd.RootCmd)
	cmd.Execute()
}
