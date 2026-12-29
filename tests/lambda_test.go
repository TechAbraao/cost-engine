package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/TechAbraao/cost-engine/cmd/commands"
	"github.com/TechAbraao/cost-engine/internal/calculator"
	"github.com/TechAbraao/cost-engine/internal/output"
	"github.com/TechAbraao/cost-engine/internal/schemas"
	"github.com/TechAbraao/cost-engine/internal/services"
	"github.com/TechAbraao/cost-engine/internal/validators"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/pricing"
)

type fakeLambdaPricingClient struct {
	groups  []string
	regions []string
}

func (client *fakeLambdaPricingClient) GetProducts(_ context.Context, input *pricing.GetProductsInput, _ ...func(*pricing.Options)) (*pricing.GetProductsOutput, error) {
	if aws.ToString(input.ServiceCode) != "AWSLambda" {
		return nil, fmt.Errorf("service code inesperado: %s", aws.ToString(input.ServiceCode))
	}
	filters := make(map[string]string, len(input.Filters))
	for _, filter := range input.Filters {
		filters[aws.ToString(filter.Field)] = aws.ToString(filter.Value)
	}
	group := filters["group"]
	client.groups = append(client.groups, group)
	client.regions = append(client.regions, filters["regionCode"])
	unit := "Requests"
	rate := "0.0000002"
	highRate := "0.0000001"
	switch group {
	case "AWS-Lambda-Requests":
	case "AWS-Lambda-Duration":
		unit = "Lambda-GB-Second"
		rate = "0.000016"
		highRate = "0.000008"
	case "AWS-Lambda-Duration-ARM":
		unit = "Lambda-GB-Second"
		rate = "0.0000133333"
		highRate = "0.0000066667"
	default:
		return nil, fmt.Errorf("grupo Lambda inesperado: %s", group)
	}
	product := fmt.Sprintf(`{"product":{"attributes":{"group":%q}},"terms":{"OnDemand":{"offer":{"priceDimensions":{"free":{"unit":%q,"beginRange":"0","pricePerUnit":{"USD":"0"}},"paid":{"unit":%q,"beginRange":"1000000","pricePerUnit":{"USD":%q}},"high":{"unit":%q,"beginRange":"2000000","pricePerUnit":{"USD":%q}}}}}}}`, group, unit, unit, rate, unit, highRate)
	return &pricing.GetProductsOutput{PriceList: []string{product}}, nil
}

func TestGetAWSLambdaEstimate(t *testing.T) {
	client := &fakeLambdaPricingClient{}
	estimate, err := services.GetAWSLambdaEstimate(context.Background(), client, schemas.LambdaInput{
		Region:       "eu-west-1",
		Invocations:  1000,
		DurationMs:   250,
		MemoryMB:     512,
		Architecture: "x86_64",
	})
	if err != nil {
		t.Fatalf("estimar custo Lambda: %v", err)
	}
	if estimate.BilledGBSeconds != 125 || math.Abs(estimate.RequestCostUSD-0.0002) > 1e-12 || math.Abs(estimate.DurationCostUSD-0.002) > 1e-12 || math.Abs(estimate.TotalUSD-0.0022) > 1e-12 {
		t.Fatalf("estimativa = %+v, valores não correspondem ao esperado", estimate)
	}
	if len(client.groups) != 2 || client.groups[0] != "AWS-Lambda-Requests" || client.groups[1] != "AWS-Lambda-Duration" {
		t.Fatalf("grupos consultados = %v", client.groups)
	}
	if len(client.regions) != 2 || client.regions[0] != "eu-west-1" || client.regions[1] != "eu-west-1" {
		t.Fatalf("regiões consultadas = %v", client.regions)
	}
}

func TestGetAWSLambdaEstimateUsesARMPriceGroup(t *testing.T) {
	client := &fakeLambdaPricingClient{}
	_, err := services.GetAWSLambdaEstimate(context.Background(), client, schemas.LambdaInput{
		Region:       "us-east-1",
		Invocations:  1,
		DurationMs:   1000,
		MemoryMB:     1024,
		Architecture: "arm64",
	})
	if err != nil {
		t.Fatalf("estimar custo Lambda ARM: %v", err)
	}
	if client.groups[1] != "AWS-Lambda-Duration-ARM" {
		t.Fatalf("grupo de duração = %q, esperado AWS-Lambda-Duration-ARM", client.groups[1])
	}
}

func TestGetAWSLambdaEstimateAppliesProgressivePricingTiers(t *testing.T) {
	client := &fakeLambdaPricingClient{}
	estimate, err := services.GetAWSLambdaEstimate(context.Background(), client, schemas.LambdaInput{
		Region:       "us-east-1",
		Invocations:  3000000,
		DurationMs:   900000,
		MemoryMB:     1024,
		Architecture: "x86_64",
	})
	if err != nil {
		t.Fatalf("estimar custo Lambda por faixas: %v", err)
	}
	if math.Abs(estimate.RequestCostUSD-0.5) > 1e-9 || math.Abs(estimate.DurationCostUSD-21616) > 1e-6 || math.Abs(estimate.TotalUSD-21616.5) > 1e-6 {
		t.Fatalf("custos por faixa = (requisições %.6f, duração %.6f, total %.6f)", estimate.RequestCostUSD, estimate.DurationCostUSD, estimate.TotalUSD)
	}
}

func TestResolveLambdaConfigurationFromArguments(t *testing.T) {
	input, err := services.ResolveLambdaConfiguration([]string{"1000", "250", "512"})
	if err != nil {
		t.Fatalf("resolver argumentos Lambda: %v", err)
	}
	if input.Region != validators.DEFAULT_REGION || input.Architecture != validators.DEFAULT_LAMBDA_ARCHITECTURE {
		t.Fatalf("região/arquitetura = %q/%q, esperadas padrão", input.Region, input.Architecture)
	}
	if input.Invocations != 1000 || input.DurationMs != 250 || input.MemoryMB != 512 {
		t.Fatalf("entrada = %+v, valores não correspondem aos argumentos", input)
	}
}

func TestResolveLambdaConfigurationFromCalculatorConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Dir(calculator.CalculatorConfigFile), 0o700); err != nil {
		t.Fatalf("criar diretório de configuração: %v", err)
	}
	content := []byte(`{
		"service": "LAMBDA",
		"currentResourceSettings": {
			"region": "eu-west-1",
			"invocations": 1000,
			"durationMs": 250,
			"memoryMb": 512,
			"architecture": "ARM64"
		}
	}`)
	if err := os.WriteFile(calculator.CalculatorConfigFile, content, 0o600); err != nil {
		t.Fatalf("criar configuração Lambda: %v", err)
	}

	input, err := services.ResolveLambdaConfiguration(nil)
	if err != nil {
		t.Fatalf("resolver configuração Lambda: %v", err)
	}
	if input.Region != "eu-west-1" || input.Invocations != 1000 || input.DurationMs != 250 || input.MemoryMB != 512 || input.Architecture != "arm64" {
		t.Fatalf("configuração resolvida = %+v", input)
	}
}

func TestValidateLambdaCurrentResourceSettings(t *testing.T) {
	if err := validators.ValidateCurrentResourceSettings("lambda", []byte(`{"invocations":10,"durationMs":100,"memoryMb":256}`)); err != nil {
		t.Fatalf("validar configuração Lambda com padrões: %v", err)
	}
	if err := validators.ValidateLambdaCurrentResourceSettings([]byte(`{"invocations":10,"memoryMb":256}`)); err == nil {
		t.Fatal("esperado erro para durationMs ausente")
	}
}

func TestValidateLambdaArgs(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantError bool
	}{
		{name: "argumentos válidos", args: []string{"1000", "250", "512"}},
		{name: "arquitetura ARM", args: []string{"1000", "250", "512", "eu-west-1", "arm64"}},
		{name: "invocações negativas", args: []string{"-1", "250", "512"}, wantError: true},
		{name: "duração não numérica", args: []string{"1000", "abc", "512"}, wantError: true},
		{name: "memória abaixo do mínimo", args: []string{"1000", "250", "127"}, wantError: true},
		{name: "arquitetura inválida", args: []string{"1000", "250", "512", "us-east-1", "arm"}, wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validators.ValidateLambdaArgs(tt.args)
			if (err != nil) != tt.wantError {
				t.Fatalf("erro = %v, wantError = %t", err, tt.wantError)
			}
		})
	}
}

func TestFormatLambdaConfiguration(t *testing.T) {
	formatted, err := output.FormatLambdaConfiguration(schemas.LambdaInput{
		Region:       "eu-west-1",
		Invocations:  1000,
		DurationMs:   250,
		MemoryMB:     512,
		Architecture: "arm64",
	})
	if err != nil {
		t.Fatalf("formatar configuração Lambda: %v", err)
	}
	var configuration output.LambdaConfiguration
	if err := json.Unmarshal(formatted, &configuration); err != nil {
		t.Fatalf("interpretar configuração Lambda formatada: %v", err)
	}
	if configuration.Region != "eu-west-1" || configuration.Invocations != 1000 || configuration.DurationMs != 250 || configuration.MemoryMB != 512 || configuration.Architecture != "arm64" {
		t.Fatalf("configuração formatada = %+v", configuration)
	}
}

func TestLambdaCommandFlagsRequireInvocationsDurationAndMemory(t *testing.T) {
	command := commands.NewLambdaCommand()
	command.SetArgs([]string{"--invocations", "1000", "--duration-ms", "250"})

	_, err := command.ExecuteC()
	if err == nil || !strings.Contains(err.Error(), "--invocations, --duration-ms e --memory-mb") {
		t.Fatalf("erro = %v, esperada mensagem sobre flags obrigatórias", err)
	}
}

func TestLambdaCommandRejectsMixingFlagsAndPositionalArguments(t *testing.T) {
	command := commands.NewLambdaCommand()
	command.SetArgs([]string{"1000", "250", "512", "--region", "eu-west-1"})

	_, err := command.ExecuteC()
	if err == nil || err.Error() != "use flags ou argumentos posicionais, não ambos" {
		t.Fatalf("erro = %v, esperada rejeição à mistura de formatos", err)
	}
}
