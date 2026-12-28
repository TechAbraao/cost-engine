package output

import (
	"encoding/json"

	"github.com/TechAbraao/cost-engine/internal/schemas"
)

type LambdaConfiguration struct {
	Region       string  `json:"region"`
	Invocations  int64   `json:"invocations"`
	DurationMs   float64 `json:"durationMs"`
	MemoryMB     int     `json:"memoryMb"`
	Architecture string  `json:"architecture"`
}

func FormatLambdaConfiguration(input schemas.LambdaInput) ([]byte, error) {
	configuration := LambdaConfiguration{
		Region:       input.Region,
		Invocations:  input.Invocations,
		DurationMs:   input.DurationMs,
		MemoryMB:     input.MemoryMB,
		Architecture: input.Architecture,
	}
	return json.MarshalIndent(configuration, "", "  ")
}
