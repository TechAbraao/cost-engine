# Cost Engine

CLI em Go para consultar preços na AWS e estimar custos de recursos.

## 1. Serviços

| Serviço | CLI | Arquivo de configuração | Documentação e exemplos |
| --- | :---: | --- | --- |
| EC2 | Sim | `events/CALCULATOR.json` | [EC2](assets/examples/aws/ec2/EC2.md) |
| S3 (requisições) | Sim | `events/CALCULATOR.json` | [S3](assets/examples/aws/s3/S3.md) |
| Lambda | Sim | `events/CALCULATOR.json` | [Lambda](assets/examples/aws/lambda/lambda.md) |
| Glue (jobs ETL Spark) | Sim | `events/CALCULATOR.json` | [Exemplo JSON](assets/examples/aws/glue/GLUE.json) |

Os exemplos de entrada e as explicações por serviço ficam em [`assets/examples/`](assets/examples/). O S3 calcula apenas as requisições informadas; armazenamento, recuperação e transferência de dados não fazem parte da estimativa atual. O Glue estima jobs ETL Spark On-Demand; crawlers, Data Catalog e jobs Python Shell não estão incluídos.

## 2. Requisitos

- Go 1.27.4 ou superior
- Credenciais AWS com permissão para consultar a AWS Price List API

Configure as credenciais usando a cadeia padrão do AWS SDK, por exemplo por meio do AWS CLI ou das variáveis de ambiente da AWS. O endpoint do cliente Pricing usa `us-east-1`; a região do recurso pode ser informada nos comandos ou na configuração e, se omitida, também usa `us-east-1`.

## 3. Configuração e uso

### 3.1. Fluxo por argumentos da CLI `(CLI Flow)`

Informe os parâmetros do recurso diretamente no comando usando flags. Os argumentos posicionais também são aceitos. Consulte os formatos aceitos na [documentação da CLI](docs/docs/usage.md).

### 3.2. Fluxo por arquivo de configuração `(JSON Flow)`

Configure o serviço e os parâmetros do recurso em `events/CALCULATOR.json` e execute o comando sem argumentos. Consulte os [exemplos por serviço](assets/examples/) para ver os formatos de configuração.

### 3.3. Comandos por categoria de serviço

Execute os comandos diretamente com `go run .`:

#### 3.3.1. Computação: EC2

```text
go run . ec2 --instance-type m5.large --hours 10
go run . ec2
```

#### 3.3.2. Armazenamento de objetos: S3

```text
go run . s3 --storage-class STANDARD --put-requests 1000 --get-requests 2500
go run . s3
```

#### 3.3.3. Funções serverless: Lambda

```text
go run . lambda --invocations 1000 --duration-ms 250 --memory-mb 512
go run . lambda
```

#### 3.3.4. Jobs ETL: AWS Glue

Informe o tipo e a quantidade de workers, o número de execuções e a duração média de cada execução:

```text
go run . glue --worker-type G.1X --number-of-workers 5 --runs 20 --average-duration-minutes 15
go run . glue
```

O segundo comando carrega `currentResourceSettings` de `events/CALCULATOR.json`. O exemplo de configuração está em [GLUE.json](assets/examples/aws/glue/GLUE.json). Também são aceitos os workers `G.1X`, `G.2X`, `G.4X`, `G.8X`, `G.12X`, `G.16X`, `R.1X`, `R.2X`, `R.4X` e `R.8X`. A estimativa usa a tarifa On-Demand por DPU-hora do grupo `ETL Job run`, com duração faturável mínima de um minuto por execução; não considera Flex, Glue 6.0+ Gen2/Graviton, free tier, impostos, créditos ou descontos.

#### 3.3.5. Flags disponíveis

| Comando | Flag | Obrigatória | Padrão | Valores ou descrição |
| --- | --- | :---: | --- | --- |
| `ec2` | `--instance-type` | Sim | - | Tipo da instância EC2 |
| `ec2` | `--hours` | Sim | - | Horas de uso |
| `ec2` | `--region` | Não | `us-east-1` | Região AWS do recurso |
| `ec2` | `--operating-system` | Não | `Linux` | Sistema operacional |
| `ec2` | `--tenancy` | Não | `Shared` | `Shared`, `Dedicated` ou `Host` |
| `s3` | `--storage-class` | Sim | - | Classe de armazenamento S3 |
| `s3` | `--put-requests` | Sim | - | Quantidade de requisições PUT |
| `s3` | `--get-requests` | Sim | - | Quantidade de requisições GET |
| `s3` | `--region` | Não | `us-east-1` | Região AWS do recurso |
| `lambda` | `--invocations` | Sim | - | Quantidade de invocações no período |
| `lambda` | `--duration-ms` | Sim | - | Duração média faturável por invocação, em milissegundos |
| `lambda` | `--memory-mb` | Sim | - | Memória configurada, entre 128 e 10240 MB |
| `lambda` | `--region` | Não | `us-east-1` | Região AWS do recurso |
| `lambda` | `--architecture` | Não | `x86_64` | `x86_64` ou `arm64` |
| `glue` | `--worker-type` | Sim | - | Tipo de worker Spark Glue |
| `glue` | `--number-of-workers` | Sim | - | Quantidade de workers por execução |
| `glue` | `--runs` | Sim | - | Quantidade de execuções no período |
| `glue` | `--average-duration-minutes` | Sim | - | Duração média de cada execução, em minutos |
| `glue` | `--region` | Não | `us-east-1` | Região AWS do recurso |

Não combine flags com argumentos posicionais. Cada execução mostra a configuração normalizada usada na consulta, independentemente de ter sido informada por flags, argumentos posicionais ou `events/CALCULATOR.json`.

Para consultar a documentação como site local, instale Node.js e npm e use:

```bash
make docs-install
make docs
```

O site local fica disponível em http://localhost:3000. Para gerar a versão de produção, execute `make docs-build`.

Para compilar a CLI em `./bin/cost-engine`:

```bash
make build
```

## 4. Testes

Os testes automatizados ficam no diretório [`tests/`](tests/). Execute-os com `go test ./tests`.

## 5. Estrutura do projeto

```text
.
├── assets/
│   ├── examples/
│   │   ├── aws/
│   │   │   ├── ec2/       # Exemplo e documentação do EC2
│   │   │   ├── glue/      # Exemplo do Glue
│   │   │   ├── lambda/    # Exemplo e documentação do Lambda
│   │   │   └── s3/        # Exemplo e documentação do S3
│   │   └── gcp/           # Exemplos GCP 
│   └── images/
├── cmd/
│   └── commands/          # Comandos da CLI
├── docs/                  # Documentação Docusaurus
├── events/                # Configurações de cálculo e comparação
├── internal/
│   ├── calculator/        # Configuração, moeda e cálculos auxiliares
│   ├── output/            # Apresentação de resultados
│   ├── provider/          # Clientes de APIs cloud
│   ├── schemas/           # Modelos de dados
│   ├── services/          # Consultas de preço por serviço
│   ├── utils/             # Utilitários disponíveis
│   └── validators/        # Validação de entradas
├── tests/                 # Testes automatizados
├── main.go                # Ponto de entrada
├── Makefile               # Atalhos de documentação
└── go.mod                 # Módulo e dependências Go
```