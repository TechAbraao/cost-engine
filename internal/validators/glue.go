package validators

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

func NormalizeGlueWorkerType(workerType string) (string, float64, error) {
	workerDPUs := map[string]float64{
		"G.1X": 1, "G.2X": 2, "G.4X": 4, "G.8X": 8, "G.12X": 12, "G.16X": 16,
		"R.1X": 1, "R.2X": 2, "R.4X": 4, "R.8X": 8,
	}
	normalized := strings.ToUpper(strings.TrimSpace(workerType))
	dpu, ok := workerDPUs[normalized]
	if !ok {
		return "", 0, fmt.Errorf("workerType Glue inválido: %q; valores aceitos: G.1X, G.2X, G.4X, G.8X, G.12X, G.16X, R.1X, R.2X, R.4X, R.8X", workerType)
	}
	return normalized, dpu, nil
}

func ValidateGlueCurrentResourceSettings(settingsBytes []byte) error {
	var settings struct {
		Region                 *string  `json:"region"`
		WorkerType             *string  `json:"workerType"`
		NumberOfWorkers        *int     `json:"numberOfWorkers"`
		Runs                   *int64   `json:"runs"`
		AverageDurationMinutes *float64 `json:"averageDurationMinutes"`
	}
	if err := json.Unmarshal(settingsBytes, &settings); err != nil {
		return fmt.Errorf("interpretar currentResourceSettings do Glue: %w", err)
	}
	if settings.WorkerType == nil {
		return fmt.Errorf("campo obrigatório %q ausente ou null", "workerType")
	}
	if settings.NumberOfWorkers == nil {
		return fmt.Errorf("campo obrigatório %q ausente ou null", "numberOfWorkers")
	}
	if settings.Runs == nil {
		return fmt.Errorf("campo obrigatório %q ausente ou null", "runs")
	}
	if settings.AverageDurationMinutes == nil {
		return fmt.Errorf("campo obrigatório %q ausente ou null", "averageDurationMinutes")
	}

	args := []string{
		*settings.WorkerType,
		strconv.Itoa(*settings.NumberOfWorkers),
		strconv.FormatInt(*settings.Runs, 10),
		strconv.FormatFloat(*settings.AverageDurationMinutes, 'f', -1, 64),
	}
	if settings.Region != nil && strings.TrimSpace(*settings.Region) != "" {
		args = append(args, strings.TrimSpace(*settings.Region))
	}
	return ValidateGlueArgs(args)
}

func ValidateGlueArgs(args []string) error {
	if len(args) != 4 && len(args) != 5 {
		return fmt.Errorf("informe workerType, numberOfWorkers, runs, averageDurationMinutes e, opcionalmente, region")
	}
	if _, _, err := NormalizeGlueWorkerType(args[0]); err != nil {
		return err
	}
	numberOfWorkers, err := strconv.Atoi(strings.TrimSpace(args[1]))
	if err != nil || numberOfWorkers < 1 {
		return fmt.Errorf("numberOfWorkers deve ser um inteiro maior que zero: %q", args[1])
	}
	runs, err := strconv.ParseInt(strings.TrimSpace(args[2]), 10, 64)
	if err != nil || runs < 0 {
		return fmt.Errorf("runs deve ser um inteiro não negativo: %q", args[2])
	}
	durationMinutes, err := strconv.ParseFloat(strings.TrimSpace(args[3]), 64)
	if err != nil || math.IsNaN(durationMinutes) || math.IsInf(durationMinutes, 0) || durationMinutes < 0 {
		return fmt.Errorf("averageDurationMinutes deve ser um número finito não negativo: %q", args[3])
	}
	if len(args) == 5 && strings.TrimSpace(args[4]) == "" {
		return fmt.Errorf("region não pode estar vazia")
	}
	return nil
}
