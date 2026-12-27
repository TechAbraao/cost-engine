---
title: Uso da CLI
---

# Uso da CLI

## EC2 com flags

Informe o tipo de instância e as horas de uso. Região e sistema operacional são opcionais; os padrões são `us-east-1` e `Linux`:

```bash
go run . ec2 --instance-type m5.large --hours 10 --region sa-east-1 --operating-system Linux
```

Também é possível informar somente os parâmetros obrigatórios:

```bash
go run . ec2 --instance-type m5.large --hours 10
```

Os argumentos posicionais continuam disponíveis, por exemplo `go run . ec2 m5.large 10`.

## EC2 usando `events/CALCULATOR.json`

Configure `events/CALCULATOR.json`:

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

Execute o comando sem argumentos:

```bash
go run . ec2
```

O CLI lê `analysisPeriodHours`, `currentResourceSettings.instanceType`, `currentResourceSettings.operatingSystem` e, opcionalmente, `currentResourceSettings.region`. Se a região for omitida, usa `us-east-1`. Região e sistema operacional participam dos filtros de preço.

## S3 com flags

Informe a classe de armazenamento e as quantidades de requisições PUT e GET. A região é opcional e, por padrão, usa `us-east-1`:

```bash
go run . s3 --storage-class STANDARD --put-requests 1000 --get-requests 2500 --region sa-east-1
```

Exemplo sem região:

```bash
go run . s3 --storage-class STANDARD --put-requests 1000 --get-requests 2500
```

Os argumentos posicionais continuam disponíveis, por exemplo `go run . s3 STANDARD 1000 2500`. O endpoint do AWS Pricing permanece em `us-east-1`; a região do recurso é aplicada ao filtro da Price List. O relatório apresenta os subtotais e totais em USD e BRL. A classe de armazenamento é validada e exibida, mas não altera as tarifas de requisição. A estimativa não inclui volume armazenado, recuperação de dados nem transferência.

## S3 usando `events/CALCULATOR.json`

Configure o arquivo para o serviço S3:

```json
{
  "service": "S3",
  "currentResourceSettings": {
    "storageClass": "STANDARD",
    "putRequests": 1000,
    "getRequests": 2500
  }
}
```

Execute sem argumentos para carregar as configurações de S3:

```bash
go run . s3
```

O campo `region` em `currentResourceSettings` é opcional e, quando omitido, usa `us-east-1`.

## Resultado

O relatório inclui a região configurada, as configurações do recurso, o SKU, o preço por hora e o total estimado em USD e BRL. A conversão para BRL usa a cotação consultada em tempo de execução.

## Limites atuais

- A consulta EC2 usa On-Demand e filtra por `instanceType`, `regionCode` e `operatingSystem`.
- O endpoint da AWS Pricing API usa `us-east-1`; a região do recurso é configurável nos comandos EC2 e S3.
- Impostos, créditos e descontos não são considerados.
