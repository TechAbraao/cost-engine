package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/TechAbraao/cost-engine/internal/calculator"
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
