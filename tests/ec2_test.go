package tests

import (
	"context"
	"encoding/json"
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

type fakeEC2PricingClient struct {
	filters map[string]string
}

func (client *fakeEC2PricingClient) GetProducts(_ context.Context, input *pricing.GetProductsInput, _ ...func(*pricing.Options)) (*pricing.GetProductsOutput, error) {
	client.filters = make(map[string]string, len(input.Filters))
	for _, filter := range input.Filters {
		client.filters[aws.ToString(filter.Field)] = aws.ToString(filter.Value)
	}
	return &pricing.GetProductsOutput{PriceList: []string{
		`{"product":{"sku":"sku-zero"},"terms":{"OnDemand":{"term":{"priceDimensions":{"rate":{"unit":"Hrs","pricePerUnit":{"USD":"0"}}}}}}}`,
		`{"product":{"sku":"sku-123"},"terms":{"OnDemand":{"term":{"priceDimensions":{"rate":{"unit":"Hrs","pricePerUnit":{"USD":"0.25"}}}}}}}`,
	}}, nil
}

func TestGetAWSEC2HourlyRateFiltersByRegionOperatingSystemAndTenancy(t *testing.T) {
	client := &fakeEC2PricingClient{}
	price, sku, err := services.GetAWSEC2HourlyRate(client, "m5.large", "eu-west-1", "Windows", "Dedicated")
	if err != nil {
		t.Fatalf("consultar preço EC2: %v", err)
	}
	if price != 0.25 || sku != "sku-123" {
		t.Fatalf("resultado = (%v, %q), esperado (0.25, sku-123)", price, sku)
	}
	if client.filters["regionCode"] != "eu-west-1" ||
		client.filters["operatingSystem"] != "Windows" ||
		client.filters["tenancy"] != "Dedicated" ||
		client.filters["preInstalledSw"] != "NA" ||
		client.filters["capacitystatus"] != "Used" {
		t.Fatalf("filtros = %v, esperado regionCode=eu-west-1, operatingSystem=Windows, tenancy=Dedicated, preInstalledSw=NA e capacitystatus=Used", client.filters)
	}
}

func TestFormatEC2Configuration(t *testing.T) {
	formatted, err := output.FormatEC2Configuration(schemas.EC2Input{
		InstanceType:    "m5.large",
		Hours:           10,
		Region:          "eu-west-1",
		OperatingSystem: "Linux",
		Tenancy:         "Dedicated",
	})
	if err != nil {
		t.Fatalf("formatar configuração EC2: %v", err)
	}

	var configuration output.EC2Configuration
	if err := json.Unmarshal(formatted, &configuration); err != nil {
		t.Fatalf("interpretar configuração EC2 formatada: %v", err)
	}
	if configuration.InstanceType != "m5.large" ||
		configuration.Hours != 10 ||
		configuration.Region != "eu-west-1" ||
		configuration.OperatingSystem != "Linux" ||
		configuration.Tenancy != "Dedicated" {
		t.Fatalf("configuração formatada contém valores inesperados: %+v", configuration)
	}
}

func TestResolveEC2InputFromArguments(t *testing.T) {
	instanceType, hours, err := services.ResolveEC2Input([]string{"m5.large", "12.5"})
	if err != nil {
		t.Fatalf("resolver argumentos: %v", err)
	}
	if instanceType != "m5.large" || hours != 12.5 {
		t.Fatalf("resultado = (%q, %.2f), esperado (m5.large, 12.50)", instanceType, hours)
	}
}

func TestResolveEC2ConfigurationRegionArgumentAndDefault(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		wantRegion  string
		wantOS      string
		wantTenancy string
	}{
		{name: "região padrão, Linux e tenancy padrão", args: []string{"m5.large", "10"}, wantRegion: validators.DEFAULT_REGION, wantOS: "Linux", wantTenancy: "Shared"},
		{name: "região informada", args: []string{"m5.large", "10", "eu-west-1"}, wantRegion: "eu-west-1", wantOS: "Linux", wantTenancy: "Shared"},
		{name: "região e sistema operacional informados", args: []string{"m5.large", "10", "eu-west-1", "Windows"}, wantRegion: "eu-west-1", wantOS: "Windows", wantTenancy: "Shared"},
		{name: "sistema operacional com região padrão", args: []string{"m5.large", "10", "", "Windows"}, wantRegion: validators.DEFAULT_REGION, wantOS: "Windows", wantTenancy: "Shared"},
		{name: "tenancy informada", args: []string{"m5.large", "10", "", "Linux", "Dedicated"}, wantRegion: validators.DEFAULT_REGION, wantOS: "Linux", wantTenancy: "Dedicated"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input, err := services.ResolveEC2Configuration(tt.args)
			if err != nil {
				t.Fatalf("resolver configuração EC2: %v", err)
			}
			if input.Region != tt.wantRegion {
				t.Fatalf("região = %q, esperada %q", input.Region, tt.wantRegion)
			}
			if input.OperatingSystem != tt.wantOS {
				t.Fatalf("sistema operacional = %q, esperado %q", input.OperatingSystem, tt.wantOS)
			}
			if input.Tenancy != tt.wantTenancy {
				t.Fatalf("tenancy = %q, esperada %q", input.Tenancy, tt.wantTenancy)
			}
		})
	}
}

func TestResolveEC2InputRejectsSingleArgument(t *testing.T) {
	if _, _, err := services.ResolveEC2Input([]string{"m5.large"}); err == nil {
		t.Fatal("esperado erro para um único argumento")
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
			"region": "eu-west-1",
			"instanceType": "t3.micro",
			"operatingSystem": "Windows",
			"tenancy": "Dedicated"
		}
	}`)
	if err := os.WriteFile(calculator.CalculatorConfigFile, content, 0o600); err != nil {
		t.Fatalf("criar configuração: %v", err)
	}

	input, err := services.ResolveEC2Configuration(nil)
	if err != nil {
		t.Fatalf("resolver configuração: %v", err)
	}
	if input.InstanceType != "t3.micro" || input.Hours != 30 || input.Region != "eu-west-1" {
		t.Fatalf("resultado = (%q, %.2f, %q), esperado (t3.micro, 30.00, eu-west-1)", input.InstanceType, input.Hours, input.Region)
	}
	if input.OperatingSystem != "Windows" {
		t.Fatalf("sistema operacional = %q, esperado Windows", input.OperatingSystem)
	}
	if input.Tenancy != "Dedicated" {
		t.Fatalf("tenancy = %q, esperado Dedicated", input.Tenancy)
	}
	var settings map[string]string
	if err := json.Unmarshal(input.CurrentResourceSettings, &settings); err != nil {
		t.Fatalf("interpretar currentResourceSettings resolvido: %v", err)
	}
	if settings["operatingSystem"] != "Windows" {
		t.Errorf("operatingSystem = %q, esperado Windows", settings["operatingSystem"])
	}
	if settings["region"] != "eu-west-1" {
		t.Errorf("region = %q, esperado eu-west-1", settings["region"])
	}
	if settings["tenancy"] != "Dedicated" {
		t.Errorf("tenancy = %q, esperado Dedicated", settings["tenancy"])
	}
}

func TestValidateEC2CurrentResourceSettings(t *testing.T) {
	tests := []struct {
		name      string
		service   string
		settings  string
		wantError bool
	}{
		{name: "todos os campos obrigatórios", service: "EC2", settings: `{"region":"us-east-1","instanceType":"m5.large","operatingSystem":"Linux"}`},
		{name: "normaliza espaços e caixa do serviço", service: " ec2 ", settings: `{"region":"us-east-1","instanceType":"m5.large","operatingSystem":"Linux"}`},
		{name: "região ausente usa default", service: "EC2", settings: `{"instanceType":"m5.large","operatingSystem":"Linux"}`},
		{name: "região personalizada válida", service: "EC2", settings: `{"region":"sa-east-1","instanceType":"m5.large","operatingSystem":"Linux"}`},
		{name: "tenancy válida", service: "EC2", settings: `{"instanceType":"m5.large","operatingSystem":"Linux","tenancy":"Dedicated"}`},
		{name: "tenancy inválida", service: "EC2", settings: `{"instanceType":"m5.large","operatingSystem":"Linux","tenancy":"invalid"}`, wantError: true},
		{name: "instanceType ausente", service: "EC2", settings: `{"region":"us-east-1","operatingSystem":"Linux"}`, wantError: true},
		{name: "operatingSystem ausente", service: "EC2", settings: `{"region":"us-east-1","instanceType":"m5.large"}`, wantError: true},
		{name: "campo obrigatório null", service: "EC2", settings: `{"region":"us-east-1","instanceType":"m5.large","operatingSystem":null}`, wantError: true},
		{name: "tipo de campo inválido", service: "EC2", settings: `{"region":"us-east-1","instanceType":123,"operatingSystem":"Linux"}`, wantError: true},
		{name: "json inválido", service: "EC2", settings: `{"instanceType":`, wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validators.ValidateCurrentResourceSettings(tt.service, []byte(tt.settings))
			if (err != nil) != tt.wantError {
				t.Fatalf("erro = %v, wantError = %t", err, tt.wantError)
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
			"instanceType": "m5.large"
		}
	}`)
	if err := os.WriteFile(calculator.CalculatorConfigFile, content, 0o600); err != nil {
		t.Fatalf("criar configuração: %v", err)
	}

	command := commands.NewEC2Command()
	err := command.RunE(command, nil)
	if err == nil {
		t.Fatal("esperado erro para operatingSystem ausente em currentResourceSettings")
	}
}

func TestEC2CommandFlagsRequireInstanceTypeAndHours(t *testing.T) {
	command := commands.NewEC2Command()
	command.SetArgs([]string{"--instance-type", "m5.large"})

	_, err := command.ExecuteC()
	if err == nil || !strings.Contains(err.Error(), "--instance-type e --hours") {
		t.Fatalf("erro = %v, esperada mensagem sobre flags obrigatórias", err)
	}
}

func TestEC2CommandRejectsMixingFlagsAndPositionalArguments(t *testing.T) {
	command := commands.NewEC2Command()
	command.SetArgs([]string{"m5.large", "10", "--region", "eu-west-1"})

	_, err := command.ExecuteC()
	if err == nil || err.Error() != "use flags ou argumentos posicionais, não ambos" {
		t.Fatalf("erro = %v, esperada rejeição à mistura de formatos", err)
	}
}
