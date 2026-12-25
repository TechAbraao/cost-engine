package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/TechAbraao/cost-engine/cmd/commands"
	"github.com/TechAbraao/cost-engine/internal/calculator"
	"github.com/TechAbraao/cost-engine/internal/validators"
)

func TestLoadCalculatorConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CALCULATOR.json")
	content := []byte(`{
		"service": "EC2",
		"description": "teste",
		"region": "sa-east-1",
		"analysisPeriodHours": 30,
		"resourceId": "i-123",
		"currentResourceSettings": {
			"instanceType": "m5.large",
			"operatingSystem": "Linux"
		}
	}`)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("criar arquivo de teste: %v", err)
	}

	config, err := calculator.LoadCalculatorConfig(path)
	if err != nil {
		t.Fatalf("carregar configuração: %v", err)
	}

	if config.Service != "EC2" {
		t.Errorf("service = %q, esperado EC2", config.Service)
	}
	if config.AnalysisPeriodHours != 30 {
		t.Errorf("analysisPeriodHours = %.2f, esperado 30", config.AnalysisPeriodHours)
	}
	var settings map[string]string
	if err := json.Unmarshal(config.CurrentResourceSettings, &settings); err != nil {
		t.Fatalf("interpretar currentResourceSettings: %v", err)
	}
	if settings["instanceType"] != "m5.large" {
		t.Errorf("instanceType = %q, esperado m5.large", settings["instanceType"])
	}
	if settings["operatingSystem"] != "Linux" {
		t.Errorf("operatingSystem = %q, esperado Linux", settings["operatingSystem"])
	}
	if config.Region != "sa-east-1" {
		t.Errorf("region = %q, esperado sa-east-1", config.Region)
	}
}

func TestLoadCalculatorConfigRejectsInvalidJSON(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CALCULATOR.json")
	if err := os.WriteFile(path, []byte(`{"service":`), 0o600); err != nil {
		t.Fatalf("criar arquivo de teste: %v", err)
	}

	if _, err := calculator.LoadCalculatorConfig(path); err == nil {
		t.Fatal("esperado erro para JSON inválido")
	}
}

func TestResolveEC2InputFromArguments(t *testing.T) {
	instanceType, hours, err := commands.ResolveEC2Input([]string{"m5.large", "12.5"})
	if err != nil {
		t.Fatalf("resolver argumentos: %v", err)
	}
	if instanceType != "m5.large" || hours != 12.5 {
		t.Fatalf("resultado = (%q, %.2f), esperado (m5.large, 12.50)", instanceType, hours)
	}
}

func TestResolveEC2InputRejectsSingleArgument(t *testing.T) {
	if _, _, err := commands.ResolveEC2Input([]string{"m5.large"}); err == nil {
		t.Fatal("esperado erro para um único argumento")
	}
}

func TestResolveEC2InputFromCalculatorConfig(t *testing.T) {
	t.Chdir(t.TempDir())

	content := []byte(`{
		"service": "EC2",
		"region": "sa-east-1",
		"analysisPeriodHours": 30,
		"currentResourceSettings": {
			"region": "us-east-1",
			"instanceType": "t3.micro",
			"operatingSystem": "Linux"
		}
	}`)
	if err := os.WriteFile("CALCULATOR.json", content, 0o600); err != nil {
		t.Fatalf("criar configuração: %v", err)
	}

	input, err := commands.ResolveEC2Configuration(nil)
	if err != nil {
		t.Fatalf("resolver configuração: %v", err)
	}
	if input.InstanceType != "t3.micro" || input.Hours != 30 || input.Region != "us-east-1" {
		t.Fatalf("resultado = (%q, %.2f, %q), esperado (t3.micro, 30.00, us-east-1)", input.InstanceType, input.Hours, input.Region)
	}
	var settings map[string]string
	if err := json.Unmarshal(input.CurrentResourceSettings, &settings); err != nil {
		t.Fatalf("interpretar currentResourceSettings resolvido: %v", err)
	}
	if settings["operatingSystem"] != "Linux" {
		t.Errorf("operatingSystem = %q, esperado Linux", settings["operatingSystem"])
	}
	if settings["region"] != "us-east-1" {
		t.Errorf("region = %q, esperado us-east-1", settings["region"])
	}
}

func TestValidateCurrentResourceSettings(t *testing.T) {
	tests := []struct {
		name      string
		settings  string
		wantValid bool
	}{
		{
			name:      "todos os campos obrigatórios presentes",
			settings:  `{"region":"us-east-1","instanceType":"m5.large","operatingSystem":"Linux"}`,
			wantValid: true,
		},
		{
			name:      "region ausente",
			settings:  `{"instanceType":"m5.large","operatingSystem":"Linux"}`,
			wantValid: false,
		},
		{
			name:      "region inválida",
			settings:  `{"region":"sa-east-1","instanceType":"m5.large","operatingSystem":"Linux"}`,
			wantValid: false,
		},
		{
			name:      "instanceType ausente",
			settings:  `{"operatingSystem":"Linux"}`,
			wantValid: false,
		},
		{
			name:      "operatingSystem ausente",
			settings:  `{"instanceType":"m5.large"}`,
			wantValid: false,
		},
		{
			name:      "campo obrigatório null",
			settings:  `{"instanceType":"m5.large","operatingSystem":null}`,
			wantValid: false,
		},
		{
			name:      "tipo de campo inválido",
			settings:  `{"instanceType":123,"operatingSystem":"Linux"}`,
			wantValid: false,
		},
		{
			name:      "json inválido",
			settings:  `{"instanceType":`,
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, err := validators.ValidateCurrentResourceSettings([]byte(tt.settings))
			if tt.wantValid {
				if err != nil {
					t.Fatalf("validação retornou erro inesperado: %v", err)
				}
				if status != 1 {
					t.Errorf("status = %d, esperado 1 para configurações válidas", status)
				}
				return
			}

			if err == nil {
				t.Fatal("esperado erro para configurações inválidas")
			}
			if status != 0 {
				t.Errorf("status = %d, esperado 0 para configurações inválidas", status)
			}
		})
	}
}

func TestEC2CommandReturnsCurrentResourceSettingsValidationError(t *testing.T) {
	t.Chdir(t.TempDir())

	content := []byte(`{
		"service": "EC2",
		"region": "us-east-1",
		"analysisPeriodHours": 10,
		"currentResourceSettings": {
			"instanceType": "m5.large",
			"operatingSystem": "Linux"
		}
	}`)
	if err := os.WriteFile(calculator.CalculatorConfigFile, content, 0o600); err != nil {
		t.Fatalf("criar configuração: %v", err)
	}

	err := commands.NewEC2Command().RunE(nil, nil)
	if err == nil {
		t.Fatal("esperado erro para region ausente em currentResourceSettings")
	}
}
