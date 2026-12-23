package tests

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/TechAbraao/cost-engine/cmd/commands"
	"github.com/TechAbraao/cost-engine/internal/calculator"
)

func TestLoadCalculatorConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CALCULATOR.json")
	content := []byte(`{
		"service": "EC2",
		"description": "teste",
		"analysisPeriodHours": 30,
		"resourceId": "i-123",
		"currentResourceSettings": {
			"instanceType": "m5.large"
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
	if config.CurrentResourceSettings.InstanceType != "m5.large" {
		t.Errorf("instanceType = %q, esperado m5.large", config.CurrentResourceSettings.InstanceType)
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
		"analysisPeriodHours": 30,
		"currentResourceSettings": {
			"instanceType": "t3.micro"
		}
	}`)
	if err := os.WriteFile("CALCULATOR.json", content, 0o600); err != nil {
		t.Fatalf("criar configuração: %v", err)
	}

	instanceType, hours, err := commands.ResolveEC2Input(nil)
	if err != nil {
		t.Fatalf("resolver configuração: %v", err)
	}
	if instanceType != "t3.micro" || hours != 30 {
		t.Fatalf("resultado = (%q, %.2f), esperado (t3.micro, 30.00)", instanceType, hours)
	}
}
