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
	if err := validateClassS3(storageClass); err != nil {
		return err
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

func validateClassS3(classS3 string) error {
	acceptedClasses := []string{
		"STANDARD",            // Uso geral, com baixa latência e alta disponibilidade.
		"INTELLIGENT_TIERING", // Move dados automaticamente entre níveis de acesso.
		"STANDARD_IA",         // Acesso infrequente, armazenado em várias zonas.
		"ONEZONE_IA",          // Acesso infrequente, armazenado em uma zona.
		"GLACIER_IR",          // Arquivamento com recuperação imediata.
		"GLACIER",             // Arquivamento com recuperação flexível.
		"DEEP_ARCHIVE",        // Arquivamento de longo prazo e acesso raro.
		"EXPRESS_ONEZONE",     // Alto desempenho em uma única zona de disponibilidade.
		"REDUCED_REDUNDANCY",  // Classe legada com redundância reduzida.
		"OUTPOSTS",            // Armazenamento local em AWS Outposts.
	}

	classS3 = strings.ToUpper(strings.TrimSpace(classS3))
	for _, acceptedClass := range acceptedClasses {
		if classS3 == acceptedClass {
			return nil
		}
	}

	return fmt.Errorf("classe de armazenamento S3 inválida: %q\nclasses S3 aceitáveis: %s", classS3, strings.Join(acceptedClasses, ", "))
}
