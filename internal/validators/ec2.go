package validators

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Regisão DEFAULT por enquanto. Logo mais terá outras regiões da AWS.
const DEFAULT_REGION string = "us-east-1"

func ValidateEC2CurrentResourceSettings(settingsBytes []byte) error {
	// Valida a estrutura do currentResourceSettings
	var settings struct {
		Region          *string `json:"region"`
		InstanceType    *string `json:"instanceType"`
		OperatingSystem *string `json:"operatingSystem"`
	}

	if err := json.Unmarshal(settingsBytes, &settings); err != nil {
		return fmt.Errorf("interpretar currentResourceSettings: %w", err)
	}

	if settings.InstanceType == nil {
		return fmt.Errorf("campo obrigatório %q ausente ou null", "instanceType")
	}
	if settings.OperatingSystem == nil {
		return fmt.Errorf("campo obrigatório %q ausente ou null", "operatingSystem")
	}
	if strings.TrimSpace(*settings.OperatingSystem) == "" {
		return fmt.Errorf("campo obrigatório %q não pode estar vazio", "operatingSystem")
	}

	return nil
}
