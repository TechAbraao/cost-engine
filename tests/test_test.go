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
	"github.com/TechAbraao/cost-engine/internal/schemas"
	"github.com/TechAbraao/cost-engine/internal/services"
	"github.com/TechAbraao/cost-engine/internal/validators"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/pricing"
)

type fakeS3PricingClient struct {
	requestedGroups []string
}

func (client *fakeS3PricingClient) GetProducts(_ context.Context, input *pricing.GetProductsInput, _ ...func(*pricing.Options)) (*pricing.GetProductsOutput, error) {
	if aws.ToString(input.ServiceCode) != "AmazonS3" {
		return nil, fmt.Errorf("service code inesperado: %s", aws.ToString(input.ServiceCode))
	}

	filters := make(map[string]string, len(input.Filters))
	for _, filter := range input.Filters {
		filters[aws.ToString(filter.Field)] = aws.ToString(filter.Value)
	}
	if filters["location"] != "US East (N. Virginia)" {
		return nil, fmt.Errorf("filtro de localização inesperado: %v", filters)
	}

	group := filters["group"]
	client.requestedGroups = append(client.requestedGroups, group)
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
		Region:       "us-east-1",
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
		name string
		args []string
	}{
		{name: "ambas as contagens válidas", args: []string{"STANDARD", "0", "25"}},
		{name: "putRequests textual", args: []string{"STANDARD", "abc", "1"}},
		{name: "putRequests decimal", args: []string{"STANDARD", "1.5", "1"}},
		{name: "putRequests negativo", args: []string{"STANDARD", "-1", "1"}},
		{name: "getRequests textual", args: []string{"STANDARD", "1", "abc"}},
		{name: "getRequests decimal", args: []string{"STANDARD", "1", "1.5"}},
		{name: "getRequests negativo", args: []string{"STANDARD", "1", "-1"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validators.ValidateS3Args(tt.args)
			if tt.name == "ambas as contagens válidas" && err != nil {
				t.Fatalf("argumentos válidos retornaram erro: %v", err)
			}
			if tt.name != "ambas as contagens válidas" && err == nil {
				t.Fatal("esperado erro para contagem inválida")
			}
		})
	}
}

func TestResolveEC2InputFromCalculatorConfig(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Dir(calculator.CalculatorConfigFile), 0o700); err != nil {
		t.Fatalf("criar diretório de configuração: %v", err)
	}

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
	if err := os.WriteFile(calculator.CalculatorConfigFile, content, 0o600); err != nil {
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
		name             string
		service          string
		settings         string
		wantError        bool
		wantErrorMessage string
	}{
		{
			name:      "EC2 com todos os campos obrigatórios",
			service:   "EC2",
			settings:  `{"region":"us-east-1","instanceType":"m5.large","operatingSystem":"Linux"}`,
			wantError: false,
		},
		{
			name:      "normaliza espaços e maiúsculas/minúsculas",
			service:   " ec2 ",
			settings:  `{"region":"us-east-1","instanceType":"m5.large","operatingSystem":"Linux"}`,
			wantError: false,
		},
		{
			name:      "region ausente",
			service:   "EC2",
			settings:  `{"instanceType":"m5.large","operatingSystem":"Linux"}`,
			wantError: true,
		},
		{
			name:      "region inválida",
			service:   "EC2",
			settings:  `{"region":"sa-east-1","instanceType":"m5.large","operatingSystem":"Linux"}`,
			wantError: true,
		},
		{
			name:      "instanceType ausente",
			service:   "EC2",
			settings:  `{"region":"us-east-1","operatingSystem":"Linux"}`,
			wantError: true,
		},
		{
			name:      "operatingSystem ausente",
			service:   "EC2",
			settings:  `{"region":"us-east-1","instanceType":"m5.large"}`,
			wantError: true,
		},
		{
			name:      "campo obrigatório null",
			service:   "EC2",
			settings:  `{"region":"us-east-1","instanceType":"m5.large","operatingSystem":null}`,
			wantError: true,
		},
		{
			name:      "tipo de campo inválido",
			service:   "EC2",
			settings:  `{"region":"us-east-1","instanceType":123,"operatingSystem":"Linux"}`,
			wantError: true,
		},
		{
			name:      "json inválido",
			service:   "EC2",
			settings:  `{"instanceType":`,
			wantError: true,
		},
		{
			name:             "currentResourceSettings S3 exige classe",
			service:          "S3",
			settings:         `{}`,
			wantError:        true,
			wantErrorMessage: `campo obrigatório "storageClass" ausente ou null`,
		},
		{
			name:             "serviço não suportado",
			service:          "Lambda",
			settings:         `{}`,
			wantError:        true,
			wantErrorMessage: `serviço não suportado: "Lambda"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validators.ValidateCurrentResourceSettings(tt.service, []byte(tt.settings))
			if (err != nil) != tt.wantError {
				t.Fatalf("erro = %v, wantError = %t", err, tt.wantError)
			}
			if tt.wantErrorMessage != "" && err.Error() != tt.wantErrorMessage {
				t.Errorf("mensagem do erro = %q, esperado %q", err, tt.wantErrorMessage)
			}
		})
	}
}

func TestEC2CommandReturnsCurrentResourceSettingsValidationError(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.MkdirAll(filepath.Dir(calculator.CalculatorConfigFile), 0o700); err != nil {
		t.Fatalf("criar diretório de configuração: %v", err)
	}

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
