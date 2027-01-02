package validators

import (
	"fmt"
	"strings"
)

func ValidateCurrentResourceSettings(service string, settings []byte) error {
	/*
		Função genérica de validação que delega à outra função específica do servico.
	*/

	switch strings.ToUpper(strings.TrimSpace(service)) {
	case "EC2":
		return ValidateEC2CurrentResourceSettings(settings)
	case "S3":
		return ValidateS3CurrentResourceSettings(settings)
	case "LAMBDA":
		return ValidateLambdaCurrentResourceSettings(settings)
	case "GLUE":
		return ValidateGlueCurrentResourceSettings(settings)
	default:
		return fmt.Errorf("serviço não suportado: %q", service)
	}
}
