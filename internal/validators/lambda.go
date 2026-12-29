package validators

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const DEFAULT_LAMBDA_ARCHITECTURE = "x86_64"

func NormalizeLambdaArchitecture(architecture string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(architecture)) {
	case "", "x86_64":
		return DEFAULT_LAMBDA_ARCHITECTURE, nil
	case "arm64":
		return "arm64", nil
	default:
		return "", fmt.Errorf("arquitetura Lambda inválida: %q; valores aceitos: x86_64, arm64", architecture)
	}
}

func ValidateLambdaCurrentResourceSettings(settingsBytes []byte) error {
	var settings struct {
		Region       *string  `json:"region"`
		Invocations  *int64   `json:"invocations"`
		DurationMs   *float64 `json:"durationMs"`
		MemoryMB     *int     `json:"memoryMb"`
		Architecture *string  `json:"architecture"`
	}
	if err := json.Unmarshal(settingsBytes, &settings); err != nil {
		return fmt.Errorf("interpretar currentResourceSettings do Lambda: %w", err)
	}
	if settings.Invocations == nil {
		return fmt.Errorf("campo obrigatório %q ausente ou null", "invocations")
	}
	if settings.DurationMs == nil {
		return fmt.Errorf("campo obrigatório %q ausente ou null", "durationMs")
	}
	if settings.MemoryMB == nil {
		return fmt.Errorf("campo obrigatório %q ausente ou null", "memoryMb")
	}

	args := []string{
		strconv.FormatInt(*settings.Invocations, 10),
		strconv.FormatFloat(*settings.DurationMs, 'f', -1, 64),
		strconv.Itoa(*settings.MemoryMB),
	}
	region := ""
	if settings.Region != nil {
		region = strings.TrimSpace(*settings.Region)
	}
	architecture := ""
	if settings.Architecture != nil {
		architecture = strings.TrimSpace(*settings.Architecture)
	}
	if architecture != "" {
		if region == "" {
			region = DEFAULT_REGION
		}
		args = append(args, region, architecture)
	} else if region != "" {
		args = append(args, region)
	}
	return ValidateLambdaArgs(args)
}

func ValidateLambdaArgs(args []string) error {
	if len(args) < 3 || len(args) > 5 {
		return fmt.Errorf("informe invocations, durationMs, memoryMb e, opcionalmente, region e architecture")
	}

	invocations, err := strconv.ParseInt(strings.TrimSpace(args[0]), 10, 64)
	if err != nil || invocations < 0 {
		return fmt.Errorf("invocations deve ser um inteiro não negativo: %q", args[0])
	}
	durationMs, err := strconv.ParseFloat(strings.TrimSpace(args[1]), 64)
	if err != nil || math.IsNaN(durationMs) || math.IsInf(durationMs, 0) || durationMs < 0 {
		return fmt.Errorf("durationMs deve ser um número finito não negativo: %q", args[1])
	}
	memoryMB, err := strconv.Atoi(strings.TrimSpace(args[2]))
	if err != nil || memoryMB < 128 || memoryMB > 10240 {
		return fmt.Errorf("memoryMb deve ser um inteiro entre 128 e 10240: %q", args[2])
	}
	if len(args) == 4 && strings.TrimSpace(args[3]) == "" {
		return fmt.Errorf("region não pode estar vazia")
	}
	if len(args) == 5 {
		if strings.TrimSpace(args[3]) == "" {
			return fmt.Errorf("region não pode estar vazia quando architecture é informada")
		}
		if _, err := NormalizeLambdaArchitecture(args[4]); err != nil {
			return err
		}
	}
	return nil
}
