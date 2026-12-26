package validators

import (
	"fmt"
	"strings"
	"errors"
)

func ValidateS3CurrentResourceSettings([]byte) error {
	return errors.New("validação de currentResourceSettings do S3 ainda não está implementada")
}

func ValidateS3Args(args[] string) error {
	if len(args) != 3 {
		return fmt.Errorf("informe storageClass, putRequests e getRequests")
	}
	var storageClass string = args[0]
	// var putRequests int = args[1]
	// var getRequests int = args[2]
	
	
	if strings.TrimSpace(storageClass) == "" {
		return fmt.Errorf(
			"O argumento 'storageClass' deve ser uma string. Valor inserido: %v", 
			storageClass,
		)
	}

	return nil
}

