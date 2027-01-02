package output

import (
	"encoding/json"

	"github.com/TechAbraao/cost-engine/internal/schemas"
)

type GlueConfiguration struct {
	Region                 string  `json:"region"`
	WorkerType             string  `json:"workerType"`
	NumberOfWorkers        int     `json:"numberOfWorkers"`
	Runs                   int64   `json:"runs"`
	AverageDurationMinutes float64 `json:"averageDurationMinutes"`
}

func FormatGlueConfiguration(input schemas.GlueInput) ([]byte, error) {
	configuration := GlueConfiguration{
		Region:                 input.Region,
		WorkerType:             input.WorkerType,
		NumberOfWorkers:        input.NumberOfWorkers,
		Runs:                   input.Runs,
		AverageDurationMinutes: input.AverageDurationMinutes,
	}
	return json.MarshalIndent(configuration, "", "  ")
}
