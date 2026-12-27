---
title: Uso da CLI
---

# Uso da CLI

## EC2 com argumentos

Informe o tipo de instância e as horas de uso:

```bash
go run . ec2 m5.large 10
```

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

O CLI lê `analysisPeriodHours`, `currentResourceSettings.region` e `currentResourceSettings.instanceType`. A região deve ser `us-east-1`; os campos de `currentResourceSettings` são validados e mostrados no relatório.

## S3 com argumentos

Informe a classe de armazenamento e as quantidades de requisições PUT e GET:

```bash
go run . s3 STANDARD 1000 2500
```

O comando consulta as tarifas de requisições na AWS Price List para `us-east-1` e exibe os subtotais e o total em USD e BRL. A classe de armazenamento é validada e exibida; as tarifas são obtidas por região e tipo de requisição. A estimativa não inclui volume armazenado, recuperação de dados nem transferência.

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

O campo `region` em `currentResourceSettings` é opcional e, quando omitido, usa `us-east-1`, a única região atualmente suportada para essa consulta.

## Resultado

O relatório inclui a região configurada, as configurações do recurso, o SKU, o preço por hora e o total estimado em USD e BRL. A conversão para BRL usa a cotação consultada em tempo de execução.

## Limites atuais

- A consulta de preço usa On-Demand e filtra apenas por `instanceType`.
- `region` e outras configurações são exibidas, mas ainda não filtram os resultados de preço.
- A consulta da AWS Pricing API usa `us-east-1`.
- Impostos, créditos e descontos não são considerados.
