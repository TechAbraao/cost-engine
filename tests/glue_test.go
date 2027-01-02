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

type fakeGluePricingClient struct {
	region string
	group  string
}

func (client *fakeGluePricingClient) GetProducts(_ context.Context, input *pricing.GetProductsInput, _ ...func(*pricing.Options)) (*pricing.GetProductsOutput, error) {
	if aws.ToString(input.ServiceCode) != "AWSGlue" {
		return nil, fmt.Errorf("service code inesperado: %s", aws.ToString(input.ServiceCode))
	}
	filters := make(map[string]string, len(input.Filters))
	for _, filter := range input.Filters {
		filters[aws.ToString(filter.Field)] = aws.ToString(filter.Value)
	}
	client.region = filters["regionCode"]
	client.group = filters["group"]
	if client.region == "" || client.group != "ETL Job run" {
		return nil, fmt.Errorf("filtros Glue inesperados: %v", filters)
	}
	unrelated := `{"product":{"productFamily":"AWS Glue","attributes":{"group":"Data catalog crawler run","usagetype":"USE1-Crawler-DPU-Hour"}},"terms":{"OnDemand":{"offer":{"priceDimensions":{"dpu":{"unit":"DPU-Hour","pricePerUnit":{"USD":"99"}}}}}}}`
	jobPrice := `{"product":{"productFamily":"AWS Glue","attributes":{"group":"ETL Job run","usagetype":"USE1-ETL-DPU-Hour"}},"terms":{"OnDemand":{"offer":{"priceDimensions":{"dpu":{"unit":"DPU-Hour","pricePerUnit":{"USD":"0.44"}}}}}}}`
	return &pricing.GetProductsOutput{PriceList: []string{unrelated, jobPrice}}, nil
}

func TestGetAWSGlueEstimate(t *testing.T) {
	client := &fakeGluePricingClient{}
	estimate, err := services.GetAWSGlueEstimate(context.Background(), client, schemas.GlueInput{
		Region:                 "eu-west-1",
		WorkerType:             "G.2X",
		NumberOfWorkers:        3,
		Runs:                   2,
		AverageDurationMinutes: 30,
	})
	if err != nil {
		t.Fatalf("estimar custo Glue: %v", err)
	}
	if estimate.WorkerDPU != 2 || estimate.TotalDPU != 6 || estimate.TotalDPUHours != 6 || math.Abs(estimate.TotalUSD-2.64) > 1e-12 {
		t.Fatalf("estimativa = %+v, valores não correspondem ao esperado", estimate)
	}
	if client.region != "eu-west-1" || client.group != "ETL Job run" {
		t.Fatalf("filtros consultados = region %q, group %q", client.region, client.group)
	}
}

func TestGetAWSGlueEstimateAppliesOneMinuteMinimumPerRun(t *testing.T) {
	client := &fakeGluePricingClient{}
	estimate, err := services.GetAWSGlueEstimate(context.Background(), client, schemas.GlueInput{
		Region:                 "us-east-1",
		WorkerType:             "G.1X",
		NumberOfWorkers:        1,
		Runs:                   2,
		AverageDurationMinutes: 0.5,
	})
	if err != nil {
		t.Fatalf("estimar custo Glue com duração inferior a um minuto: %v", err)
	}
	if estimate.BillableDurationMinutes != 1 || math.Abs(estimate.TotalDPUHours-(2.0/60)) > 1e-12 {
		t.Fatalf("uso faturável = %+v, esperada duração mínima de um minuto por execução", estimate)
	}
}

func TestResolveGlueConfigurationFromArguments(t *testing.T) {
	input, err := services.ResolveGlueConfiguration([]string{"g.2x", "3", "2", "30"})
	if err != nil {
		t.Fatalf("resolver argumentos Glue: %v", err)
	}
	if input.Region != validators.DEFAULT_REGION || input.WorkerType != "G.2X" || input.NumberOfWorkers != 3 || input.Runs != 2 || input.AverageDurationMinutes != 30 {
		t.Fatalf("entrada resolvida = %+v", input)
	}
}

func TestResolveGlueConfigurationFromCalculatorConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Dir(calculator.CalculatorConfigFile), 0o700); err != nil {
		t.Fatalf("criar diretório de configuração: %v", err)
	}
	content := []byte(`{
		"service": "GLUE",
		"currentResourceSettings": {
			"workerType": "g.1x",
			"numberOfWorkers": 5,
			"runs": 20,
			"averageDurationMinutes": 15
		}
	}`)
	if err := os.WriteFile(calculator.CalculatorConfigFile, content, 0o600); err != nil {
		t.Fatalf("criar configuração Glue: %v", err)
	}

	input, err := services.ResolveGlueConfiguration(nil)
	if err != nil {
		t.Fatalf("resolver configuração Glue: %v", err)
	}
	if input.Region != validators.DEFAULT_REGION || input.WorkerType != "G.1X" || input.NumberOfWorkers != 5 || input.Runs != 20 || input.AverageDurationMinutes != 15 {
		t.Fatalf("configuração resolvida = %+v", input)
	}
}

func TestValidateGlueCurrentResourceSettings(t *testing.T) {
	if err := validators.ValidateCurrentResourceSettings("glue", []byte(`{"workerType":"G.1X","numberOfWorkers":1,"runs":0,"averageDurationMinutes":0}`)); err != nil {
		t.Fatalf("validar configuração Glue: %v", err)
	}
	if err := validators.ValidateGlueCurrentResourceSettings([]byte(`{"workerType":"G.1X","numberOfWorkers":1,"runs":1}`)); err == nil || !strings.Contains(err.Error(), `"averageDurationMinutes"`) {
		t.Fatalf("erro = %v, esperado campo averageDurationMinutes ausente", err)
	}
}

func TestValidateGlueArgsRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		args []string
	}{
		{name: "worker desconhecido", args: []string{"G.3X", "1", "1", "10"}},
		{name: "workers zerados", args: []string{"G.1X", "0", "1", "10"}},
		{name: "execuções negativas", args: []string{"G.1X", "1", "-1", "10"}},
		{name: "duração infinita", args: []string{"G.1X", "1", "1", "+Inf"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := validators.ValidateGlueArgs(test.args); err == nil {
				t.Fatal("esperado erro de validação")
			}
		})
	}
}

func TestFormatGlueConfiguration(t *testing.T) {
	formatted, err := output.FormatGlueConfiguration(schemas.GlueInput{
		Region:                 "eu-west-1",
		WorkerType:             "G.1X",
		NumberOfWorkers:        5,
		Runs:                   20,
		AverageDurationMinutes: 15,
	})
	if err != nil {
		t.Fatalf("formatar configuração Glue: %v", err)
	}
	var configuration output.GlueConfiguration
	if err := json.Unmarshal(formatted, &configuration); err != nil {
		t.Fatalf("interpretar configuração Glue formatada: %v", err)
	}
	if configuration.Region != "eu-west-1" || configuration.WorkerType != "G.1X" || configuration.NumberOfWorkers != 5 || configuration.Runs != 20 || configuration.AverageDurationMinutes != 15 {
		t.Fatalf("configuração formatada = %+v", configuration)
	}
}

func TestGlueCommandFlagsRequireAllUsageFields(t *testing.T) {
	command := commands.NewGlueCommand()
	command.SetArgs([]string{"--worker-type", "G.1X", "--number-of-workers", "2"})
	_, err := command.ExecuteC()
	if err == nil || !strings.Contains(err.Error(), "--worker-type, --number-of-workers, --runs e --average-duration-minutes") {
		t.Fatalf("erro = %v, esperada mensagem sobre flags obrigatórias", err)
	}
}

func TestGlueCommandRejectsMixingFlagsAndPositionalArguments(t *testing.T) {
	command := commands.NewGlueCommand()
	command.SetArgs([]string{"G.1X", "2", "1", "10", "--region", "eu-west-1"})
	_, err := command.ExecuteC()
	if err == nil || err.Error() != "use flags ou argumentos posicionais, não ambos" {
		t.Fatalf("erro = %v, esperada rejeição à mistura de formatos", err)
	}
}
