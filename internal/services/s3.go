package services

import (
	"github.com/TechAbraao/cost-engine/internal/validators"

	//"encoding/json"
	"fmt"
)

func ResolveS3Configuration(args []string) (string, error) {
	// var argsLength int = len(args)

	fmt.Println("Resolvendo os argumentos")
	if err := validators.ValidateS3Args(args); err != nil {
		return "", err
	}

	return "ok", nil
}
