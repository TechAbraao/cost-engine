---
title: Uso da CLI
---

# Uso da CLI

## EC2 com argumentos

Informe o tipo de instância e as horas de uso:

```bash
go run . ec2 m5.large 10
```

## EC2 usando `CALCULATOR.json`

Configure o arquivo na raiz do repositório:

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

## Resultado

O relatório inclui a região configurada, as configurações do recurso, o SKU, o preço por hora e o total estimado em USD e BRL. A conversão para BRL usa a cotação consultada em tempo de execução.

## Limites atuais

- A consulta de preço usa On-Demand e filtra apenas por `instanceType`.
- `region` e outras configurações são exibidas, mas ainda não filtram os resultados de preço.
- A consulta da AWS Pricing API usa `us-east-1`.
- Impostos, créditos e descontos não são considerados.
