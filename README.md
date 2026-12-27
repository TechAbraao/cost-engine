# Cost Engine

CLI em Go para estimar custos de recursos AWS.

| Serviço | CLI | `CALCULATOR.json` |
| --- | :---: | :---: |
| EC2 | Sim | Sim |
| S3 (requisições) | Sim | Não |
| Lambda | Não | Não |
| Glue | Não | Não |

## Requisitos

- Go 1.27 ou superior
- Credenciais AWS com acesso à AWS Price List API

Configure as credenciais pelo AWS CLI (`aws configure`) ou pelas variáveis `AWS_ACCESS_KEY_ID` e `AWS_SECRET_ACCESS_KEY`. O cliente Pricing usa `us-east-1`.

## Uso

Consulte a [documentação do projeto](docs/docs/intro.md). Para executá-la como site local, instale Node.js 18+ e npm e use os comandos Make:

```bash
make              # Lista os comandos disponíveis
make help         # Mostra a ajuda
make docs-install # Instala as dependências
make docs         # Inicia o site local
```

Após iniciar o servidor, acesse http://localhost:3000. Para gerar o site de documentação para produção, execute `make docs-build`.

Passe o tipo de instância e as horas:

```bash
go run . ec2 m5.large 10
```

Ou configure [CALCULATOR.json](CALCULATOR.json) e execute sem argumentos:

```json
{
  "service": "EC2",
  "analysisPeriodHours": 10,
  "currentResourceSettings": {
    "region": "us-east-1",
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