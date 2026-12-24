package validators

import (
	"encoding/json"
	"fmt"
)

func ValidateCurrentResourceSettings(settingsBytes []byte) (int, error) {
    var settings struct {
        InstanceType    *string `json:"instanceType"`
        OperatingSystem *string `json:"operatingSystem"`
    }

    if err := json.Unmarshal(settingsBytes, &settings); err != nil {
        return 0, fmt.Errorf("interpretar currentResourceSettings: %w", err)
    }

    if settings.InstanceType == nil {
        return 0, fmt.Errorf("campo obrigatório %q ausente ou null", "instanceType")
    }
    if settings.OperatingSystem == nil {
        return 0, fmt.Errorf("campo obrigatório %q ausente ou null", "operatingSystem")
    }

    return 1, nil
}
