package calculator

import (
	"encoding/json"
	"fmt"
	"os"
)

const CalculatorConfigFile = "CALCULATOR.json"

type CalculatorConfig struct {
	Service                 string  `json:"service"`
	Description             string  `json:"description"`
	AnalysisPeriodHours     float64 `json:"analysisPeriodHours"`
	ResourceID              string  `json:"resourceId"`
	CurrentResourceSettings struct {
		InstanceType string `json:"instanceType"`
	} `json:"currentResourceSettings"`
}

func LoadCalculatorConfig(path string) (*CalculatorConfig, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("ler arquivo %q: %w", path, err)
	}

	var config CalculatorConfig
	if err := json.Unmarshal(content, &config); err != nil {
		return nil, fmt.Errorf("interpretar arquivo %q: %w", path, err)
	}

	return &config, nil
}
