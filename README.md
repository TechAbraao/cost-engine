# Cost Engine

CLI em Go para estimar custos de recursos AWS.

| Serviço | CLI | `CALCULATOR.json` |
| --- | :---: | :---: |
| EC2 | Sim | Sim |
| S3 | Não | Não |
| Lambda | Não | Não |
| Glue | Não | Não |

## Requisitos

- Go 1.27 ou superior
- Credenciais AWS com acesso à AWS Price List API

Configure as credenciais pelo AWS CLI (`aws configure`) ou pelas variáveis `AWS_ACCESS_KEY_ID` e `AWS_SECRET_ACCESS_KEY`. O cliente Pricing usa `us-east-1`.

## Uso

Consulte a [documentação do projeto](docs/docs/intro.md). Para iniciar o site local, instale as dependências com `make docs-install` e execute `make docs`.

Passe o tipo de instância e as horas:

```bash
go run . ec2 m5.large 10
```

Ou configure [CALCULATOR.json](CALCULATOR.json) e execute sem argumentos:

```json
{
  "service": "EC2",
  "region": "us-east-1",
  "analysisPeriodHours": 10,
  "currentResourceSettings": {
    "instanceType": "m5.large",
    "operatingSystem": "Linux"
  }
}
```

```bash
go run . ec2
```

O comando exibe as configurações, o preço por hora e a estimativa em USD e BRL. Para compilar:

```bash
go build -o bin/cost-engine .
```

## Limitações

- A consulta de preço filtra apenas por `instanceType` e usa preços On-Demand; outras configurações são exibidas, mas ainda não filtram os resultados.
- `region` no JSON é exibida, mas a consulta de preços continua usando `us-east-1`.
- Valores não incluem impostos, créditos ou descontos. A conversão para BRL usa a cotação consultada em tempo de execução.
