package validators

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func ValidateS3CurrentResourceSettings([]byte) error {
	return errors.New("validação de currentResourceSettings do S3 ainda não está implementada")
}

func ValidateS3Args(args []string) error {
	if len(args) != 3 {
		return fmt.Errorf("informe storageClass, putRequests e getRequests")
	}
	// storageClass: nome textual da classe de armazenamento do S3.
	storageClass := strings.TrimSpace(args[0])
	// putRequests: quantidade de requisições PUT, como inteiro não negativo.
	putRequests := strings.TrimSpace(args[1])
	// getRequests: quantidade de requisições GET, como inteiro não negativo.
	getRequests := strings.TrimSpace(args[2])

	if storageClass == "" {
		return fmt.Errorf("o argumento 'storageClass' não pode estar vazio")
	}
	if _, err := strconv.ParseFloat(storageClass, 64); err == nil || errors.Is(err, strconv.ErrRange) {
		return fmt.Errorf("o argumento 'storageClass' deve ser um nome de classe do S3, não um número: %q", storageClass)
	}
	putCount, err := strconv.Atoi(putRequests)
	if err != nil || putCount < 0 {
		return fmt.Errorf("o argumento 'putRequests' deve ser um inteiro não negativo: %q", putRequests)
	}
	getCount, err := strconv.Atoi(getRequests)
	if err != nil || getCount < 0 {
		return fmt.Errorf("o argumento 'getRequests' deve ser um inteiro não negativo: %q", getRequests)
	}

	return nil
}
