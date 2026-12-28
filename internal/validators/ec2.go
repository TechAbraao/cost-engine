package validators

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Regisão DEFAULT por enquanto. Logo mais terá outras regiões da AWS.
const DEFAULT_REGION string = "us-east-1"
const DEFAULT_EC2_TENANCY = "Shared"

func NormalizeEC2Tenancy(tenancy string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(tenancy)) {
	case "", "shared":
		return DEFAULT_EC2_TENANCY, nil
	case "dedicated":
		return "Dedicated", nil
	case "host":
		return "Host", nil
	default:
		return "", fmt.Errorf("tenancy EC2 inválido: %q; valores aceitos: Shared, Dedicated, Host", tenancy)
	}
}

func ValidateEC2CurrentResourceSettings(settingsBytes []byte) error {
	// Valida a estrutura do currentResourceSettings
	var settings struct {
		Region          *string `json:"region"`
		InstanceType    *string `json:"instanceType"`
		OperatingSystem *string `json:"operatingSystem"`
		Tenancy         *string `json:"tenancy"`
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
	if settings.Tenancy != nil {
		if _, err := NormalizeEC2Tenancy(*settings.Tenancy); err != nil {
			return err
		}
	}

	return nil
}
