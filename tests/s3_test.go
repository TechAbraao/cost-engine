package tests

import (
	"context"
	"encoding/json"
	"fmt"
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

type fakeS3PricingClient struct {
	requestedGroups  []string
	requestedRegions []string
}

func (client *fakeS3PricingClient) GetProducts(_ context.Context, input *pricing.GetProductsInput, _ ...func(*pricing.Options)) (*pricing.GetProductsOutput, error) {
	if aws.ToString(input.ServiceCode) != "AmazonS3" {
		return nil, fmt.Errorf("service code inesperado: %s", aws.ToString(input.ServiceCode))
	}

	filters := make(map[string]string, len(input.Filters))
	for _, filter := range input.Filters {
		filters[aws.ToString(filter.Field)] = aws.ToString(filter.Value)
	}
	if filters["regionCode"] == "" {
		return nil, fmt.Errorf("filtro regionCode ausente: %v", filters)
	}

	group := filters["group"]
	client.requestedGroups = append(client.requestedGroups, group)
	client.requestedRegions = append(client.requestedRegions, filters["regionCode"])
	rate := map[string]string{
		"S3-API-Tier1": "0.000005",
		"S3-API-Tier2": "0.0000004",
	}[group]
	if rate == "" {
		return nil, fmt.Errorf("grupo de requisições inesperado: %s", group)
	}

	usageTier := strings.TrimPrefix(group, "S3-API-")
	annotation := fmt.Sprintf(`{"product":{"productFamily":"API Request","attributes":{"usagetype":"Requests-Annotation-%s"}},"terms":{"OnDemand":{"offer":{"priceDimensions":{"request":{"unit":"Requests","pricePerUnit":{"USD":"99"}}}}}}}`, usageTier)
	price := fmt.Sprintf(`{"product":{"productFamily":"API Request","attributes":{"usagetype":"Requests-%s"}},"terms":{"OnDemand":{"offer":{"priceDimensions":{"request":{"unit":"Requests","pricePerUnit":{"USD":"%s"}}}}}}}`, usageTier, rate)
	return &pricing.GetProductsOutput{PriceList: []string{annotation, price}}, nil
}

func TestGetAWSS3RequestEstimate(t *testing.T) {
	client := &fakeS3PricingClient{}
	estimate, err := services.GetAWSS3RequestEstimate(context.Background(), client, schemas.S3Input{
		Region:       "eu-west-1",
		StorageClass: "STANDARD",
		PutRequests:  1000,
		GetRequests:  2500,
	})
	if err != nil {
		t.Fatalf("estimar custo das requisições S3: %v", err)
	}

	if estimate.PutTotalUSD != 0.005 || estimate.GetTotalUSD != 0.001 || estimate.TotalUSD != 0.006 {
		t.Fatalf("estimativa = (PUT %.9f, GET %.9f, total %.9f), esperado (0.005, 0.001, 0.006)", estimate.PutTotalUSD, estimate.GetTotalUSD, estimate.TotalUSD)
	}
	if len(client.requestedGroups) != 2 || client.requestedGroups[0] != "S3-API-Tier1" || client.requestedGroups[1] != "S3-API-Tier2" {
		t.Fatalf("grupos consultados = %v, esperado [S3-API-Tier1 S3-API-Tier2]", client.requestedGroups)
	}
	if len(client.requestedRegions) != 2 || client.requestedRegions[0] != "eu-west-1" || client.requestedRegions[1] != "eu-west-1" {
		t.Fatalf("regiões consultadas = %v, esperado [eu-west-1 eu-west-1]", client.requestedRegions)
	}
}

func TestFormatS3Configuration(t *testing.T) {
	formatted, err := output.FormatS3Configuration(schemas.S3Input{
		Region:       "eu-west-1",
		StorageClass: "STANDARD",
		PutRequests:  1000,
		GetRequests:  2500,
	})
	if err != nil {
		t.Fatalf("formatar configuração S3: %v", err)
	}

	var configuration output.S3Configuration
	if err := json.Unmarshal(formatted, &configuration); err != nil {
		t.Fatalf("interpretar configuração S3 formatada: %v", err)
	}
	if configuration.Region != "eu-west-1" ||
		configuration.StorageClass != "STANDARD" ||
		configuration.PutRequests != 1000 ||
		configuration.GetRequests != 2500 {
		t.Fatalf("configuração formatada contém valores inesperados: %+v", configuration)
	}
}

func TestResolveS3ConfigurationFromCalculatorConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Dir(calculator.CalculatorConfigFile), 0o700); err != nil {
		t.Fatalf("criar diretório de configuração: %v", err)
	}

	content := []byte(`{
		"service": "S3",
		"currentResourceSettings": {
			"storageClass": "STANDARD",
			"putRequests": 1000,
			"getRequests": 2500
		}
	}`)
	if err := os.WriteFile(calculator.CalculatorConfigFile, content, 0o600); err != nil {
		t.Fatalf("criar configuração S3: %v", err)
	}

	input, err := services.ResolveS3Configuration(nil)
	if err != nil {
		t.Fatalf("resolver configuração S3: %v", err)
	}
	if input.Region != validators.DEFAULT_REGION || input.StorageClass != "STANDARD" || input.PutRequests != 1000 || input.GetRequests != 2500 {
		t.Fatalf("configuração = %+v, valores não correspondem ao arquivo", input)
	}
}

func TestResolveS3ConfigurationRegionArgument(t *testing.T) {
	input, err := services.ResolveS3Configuration([]string{"STANDARD", "100", "200", "eu-west-1"})
	if err != nil {
		t.Fatalf("resolver argumentos S3: %v", err)
	}
	if input.Region != "eu-west-1" {
		t.Fatalf("região = %q, esperada eu-west-1", input.Region)
	}
}

func TestValidateS3CurrentResourceSettings(t *testing.T) {
	err := validators.ValidateCurrentResourceSettings("S3", []byte(`{}`))
	if err == nil || err.Error() != `campo obrigatório "storageClass" ausente ou null` {
		t.Fatalf("erro = %v, esperado campo obrigatório storageClass", err)
	}
}

func TestValidateS3ArgsStorageClassMustBeText(t *testing.T) {
	tests := []struct {
		name         string
		storageClass string
		wantError    bool
	}{
		{name: "classe textual", storageClass: "STANDARD_IA"},
		{name: "classe aceita sem distinção de caixa", storageClass: "standard"},
		{name: "classe desconhecida", storageClass: "INVALID_CLASS", wantError: true},
		{name: "número inteiro", storageClass: "123", wantError: true},
		{name: "número decimal", storageClass: "12.5", wantError: true},
		{name: "vazio", storageClass: "   ", wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validators.ValidateS3Args([]string{tt.storageClass, "0", "0"})
			if (err != nil) != tt.wantError {
				t.Fatalf("erro = %v, wantError = %t", err, tt.wantError)
			}
		})
	}
}

func TestValidateS3ArgsRequestCountsMustBeNonNegativeIntegers(t *testing.T) {
	tests := []struct {
		name      string
		args      []string
		wantError bool
	}{
		{name: "contagens válidas", args: []string{"STANDARD", "0", "25"}},
		{name: "região opcional válida", args: []string{"STANDARD", "0", "25", "eu-west-1"}},
		{name: "putRequests textual", args: []string{"STANDARD", "abc", "1"}, wantError: true},
		{name: "putRequests decimal", args: []string{"STANDARD", "1.5", "1"}, wantError: true},
		{name: "putRequests negativo", args: []string{"STANDARD", "-1", "1"}, wantError: true},
		{name: "getRequests textual", args: []string{"STANDARD", "1", "abc"}, wantError: true},
		{name: "getRequests decimal", args: []string{"STANDARD", "1", "1.5"}, wantError: true},
		{name: "getRequests negativo", args: []string{"STANDARD", "1", "-1"}, wantError: true},
		{name: "região vazia", args: []string{"STANDARD", "1", "1", " "}, wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validators.ValidateS3Args(tt.args)
			if (err != nil) != tt.wantError {
				t.Fatalf("erro = %v, wantError = %t", err, tt.wantError)
			}
		})
	}
}

func TestS3CommandFlagsRequireStorageClassAndRequestCounts(t *testing.T) {
	command := commands.NewS3Command()
	command.SetArgs([]string{"--storage-class", "STANDARD", "--put-requests", "1000"})

	_, err := command.ExecuteC()
	if err == nil || !strings.Contains(err.Error(), "--storage-class, --put-requests e --get-requests") {
		t.Fatalf("erro = %v, esperada mensagem sobre flags obrigatórias", err)
	}
}

func TestS3CommandRejectsMixingFlagsAndPositionalArguments(t *testing.T) {
	command := commands.NewS3Command()
	command.SetArgs([]string{"STANDARD", "1000", "2500", "--region", "eu-west-1"})

	_, err := command.ExecuteC()
	if err == nil || err.Error() != "use flags ou argumentos posicionais, não ambos" {
		t.Fatalf("erro = %v, esperada rejeição à mistura de formatos", err)
	}
}
