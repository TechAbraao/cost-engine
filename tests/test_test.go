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
			name:      "região ausente usa default",
			service:   "EC2",
			settings:  `{"instanceType":"m5.large","operatingSystem":"Linux"}`,
			wantError: false,
		},
		{
			name:      "região personalizada válida",
			service:   "EC2",
			settings:  `{"region":"sa-east-1","instanceType":"m5.large","operatingSystem":"Linux"}`,
			wantError: false,
		},
		{
			name:      "tenancy válida",
			service:   "EC2",
			settings:  `{"instanceType":"m5.large","operatingSystem":"Linux","tenancy":"Dedicated"}`,
			wantError: false,
		},
		{
			name:      "tenancy inválida",
			service:   "EC2",
			settings:  `{"instanceType":"m5.large","operatingSystem":"Linux","tenancy":"invalid"}`,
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
