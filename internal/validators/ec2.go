package validators

import (
	"encoding/json"
	"fmt"
)

// Regisão DEFAULT por enquanto. Logo mais terá outras regiões da AWS.
const DEFAULT_REGION string = "us-east-1"

func ValidateCurrentResourceSettings(settingsBytes []byte) (int, error) {
    // Valida a estrutura do currentResourceSettings
    var settings struct {
        Region          *string `json:"region"`
        InstanceType    *string `json:"instanceType"`
        OperatingSystem *string `json:"operatingSystem"`
    }

    if err := json.Unmarshal(settingsBytes, &settings); err != nil {
        return 0, fmt.Errorf("interpretar currentResourceSettings: %w", err)
    }

    if settings.Region == nil || *settings.Region != DEFAULT_REGION {
        return 0, fmt.Errorf("campo obrigatório %q ausente ou região inválida, default é 'us-east-1'", "region")
    }

    if settings.InstanceType == nil {
        return 0, fmt.Errorf("campo obrigatório %q ausente ou null", "instanceType")
    }
    if settings.OperatingSystem == nil {
        return 0, fmt.Errorf("campo obrigatório %q ausente ou null", "operatingSystem")
    }

    return 1, nil
}
