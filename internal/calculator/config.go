package calculator

import (
	"github.com/TechAbraao/cost-engine/internal/schemas"

	"encoding/json"
	"fmt"
	"os"
)

const CalculatorConfigFile = "events/CALCULATOR.json"
const CompareConfigFile = "events/COMPARE.json"

func LoadCalculatorConfig(path string) (*schemas.CalculatorConfig, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("ler arquivo %q: %w", path, err)
	}

	var config schemas.CalculatorConfig
	if err := json.Unmarshal(content, &config); err != nil {
		return nil, fmt.Errorf("interpretar arquivo %q: %w", path, err)
	}

	return &config, nil
}

func LoadCompareConfig(path string) (*schemas.CalculatorConfig, error) {
	return LoadCalculatorConfig(path)
}
