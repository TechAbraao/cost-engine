# Cost Engine

CLI em Go para consultar preços na AWS e estimar custos de recursos.

## Serviços

| Serviço | CLI | Arquivo de configuração | Documentação e exemplos |
| --- | :---: | --- | --- |
| EC2 | Sim | `events/CALCULATOR.json` | [EC2](assets/examples/aws/ec2/EC2.md) |
| S3 (requisições) | Sim | `events/CALCULATOR.json` | [S3](assets/examples/aws/s3/S3.md) |
| Lambda | Sim | `events/CALCULATOR.json` | [Lambda](assets/examples/aws/lambda/lambda.md) |
| Glue | Não | - | - |

Os exemplos de entrada e as explicações por serviço ficam em [`assets/examples/`](assets/examples/). O S3 calcula apenas as requisições informadas; armazenamento, recuperação e transferência de dados não fazem parte da estimativa atual.

## Requisitos

- Go 1.27.4 ou superior
- Credenciais AWS com permissão para consultar a AWS Price List API

Configure as credenciais usando a cadeia padrão do AWS SDK, por exemplo por meio do AWS CLI ou das variáveis de ambiente da AWS. O endpoint do cliente Pricing usa `us-east-1`; a região do recurso pode ser informada nos comandos ou na configuração e, se omitida, também usa `us-east-1`.

## Configuração e uso

### Fluxo por argumentos da CLI `(CLI Flow)`

Informe os parâmetros do recurso diretamente no comando usando flags. Os argumentos posicionais também são aceitos. Consulte os formatos aceitos na [documentação da CLI](docs/docs/usage.md).

### Fluxo por arquivo de configuração `(JSON Flow)`

Configure o serviço e os parâmetros do recurso em `events/CALCULATOR.json` e execute o comando sem argumentos. Consulte os [exemplos por serviço](assets/examples/) para ver os formatos de configuração.

### Comandos por categoria de serviço

Execute os comandos diretamente com `go run .`:

#### Computação: EC2

```text
go run . ec2 --instance-type m5.large --hours 10
go run . ec2
```

#### Armazenamento de objetos: S3

```text
go run . s3 --storage-class STANDARD --put-requests 1000 --get-requests 2500
go run . s3
```

#### Funções serverless: Lambda

```text
go run . lambda --invocations 1000 --duration-ms 250 --memory-mb 512
go run . lambda
```

O primeiro exemplo usa flags; o segundo carrega `events/CALCULATOR.json`. `--region` é opcional e usa `us-east-1`; `--architecture` aceita `x86_64` ou `arm64` e usa `x86_64` por padrão. O cálculo estima invocações e duração em USD e BRL; não inclui free tier nem provisioned concurrency. Veja a [documentação do Lambda](assets/examples/aws/lambda/lambda.md) para os campos e a fórmula.

No EC2, `--operating-system` é opcional e usa `Linux` por padrão; `--tenancy` aceita `Shared`, `Dedicated` ou `Host` e usa `Shared` por padrão. Em EC2, S3 e Lambda, `--region` é opcional e usa `us-east-1` por padrão. Não combine flags com argumentos posicionais.

Cada execução mostra a configuração normalizada usada na consulta, independentemente de ter sido informada por flags, argumentos posicionais ou `events/CALCULATOR.json`.

Para consultar a documentação como site local, instale Node.js e npm e use:

```bash
make docs-install
make docs
```

O site local fica disponível em http://localhost:3000. Para gerar a versão de produção, execute `make docs-build`.

Para compilar a CLI:

```bash
go build -o bin/cost-engine .
```

## Testes

Os testes automatizados ficam no diretório [`tests/`](tests/). Execute-os com `go test ./tests`.

## Estrutura do projeto

```text
.
├── assets/
│   ├── examples/
│   │   ├── aws/
│   │   │   ├── ec2/       # Exemplo e documentação do EC2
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