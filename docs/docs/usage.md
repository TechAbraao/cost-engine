---
title: Uso da CLI
---

# Uso da CLI

## Computação: EC2 com flags

Informe o tipo de instância e as horas de uso. Região, sistema operacional e tenancy são opcionais; os padrões são `us-east-1`, `Linux` e `Shared`:

```bash
go run . ec2 --instance-type m5.large --hours 10 --region sa-east-1 --operating-system Linux --tenancy Dedicated
```

Também é possível informar somente os parâmetros obrigatórios:

```bash
go run . ec2 --instance-type m5.large --hours 10
```

Os argumentos posicionais continuam disponíveis, por exemplo `go run . ec2 m5.large 10` ou `go run . ec2 m5.large 10 us-east-1 Linux Dedicated`.

## Computação: EC2 usando `events/CALCULATOR.json`

Configure `events/CALCULATOR.json`:

```json
{
  "service": "EC2",
  "analysisPeriodHours": 10,
  "currentResourceSettings": {
    "region": "us-east-1",
    "instanceType": "m5.large",
    "operatingSystem": "Linux",
    "tenancy": "Shared"
  }
}
```

Execute o comando sem argumentos:

```bash
go run . ec2
```

O CLI lê `analysisPeriodHours` e os campos de `currentResourceSettings`. `region` é opcional e usa `us-east-1` quando omitida; `tenancy` também é opcional e usa `Shared`. Informe `operatingSystem` em `currentResourceSettings`.

## Armazenamento de objetos: S3 com flags

Informe a classe de armazenamento e as quantidades de requisições PUT e GET. A região é opcional e, por padrão, usa `us-east-1`:

```bash
go run . s3 --storage-class STANDARD --put-requests 1000 --get-requests 2500 --region sa-east-1
```

Exemplo sem região:

```bash
go run . s3 --storage-class STANDARD --put-requests 1000 --get-requests 2500
```

Os argumentos posicionais continuam disponíveis, por exemplo `go run . s3 STANDARD 1000 2500`. O endpoint do AWS Pricing permanece em `us-east-1`; a região do recurso é aplicada ao filtro da Price List. O relatório apresenta os subtotais e totais em USD e BRL. A classe de armazenamento é validada e exibida, mas não altera as tarifas de requisição. A estimativa não inclui volume armazenado, recuperação de dados nem transferência.

## Armazenamento de objetos: S3 usando `events/CALCULATOR.json`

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

## Funções serverless: AWS Lambda

Informe a quantidade de invocações, duração média faturável e memória configurada. Região e arquitetura são opcionais; os padrões são `us-east-1` e `x86_64`:

```bash
go run . lambda --invocations 1000 --duration-ms 250 --memory-mb 512 --region us-east-1 --architecture x86_64
```

Os argumentos posicionais também são aceitos, nesta ordem: invocações, duração em milissegundos, memória em megabytes, região e arquitetura. Por exemplo: `go run . lambda 1000 250 512`.

As flags obrigatórias são `--invocations`, `--duration-ms` e `--memory-mb`. Invocações devem ser um inteiro não negativo; a duração deve ser um número não negativo; a memória aceita inteiros de 128 a 10240 MB. A arquitetura aceita `x86_64` ou `arm64`.

Para carregar a entrada de `events/CALCULATOR.json`, configure `service` como `LAMBDA` e informe `invocations`, `durationMs` e `memoryMb` em `currentResourceSettings`. `region` é opcional e usa `us-east-1`; `architecture` é opcional e usa `x86_64`.

```json
{
  "service": "LAMBDA",
  "currentResourceSettings": {
    "region": "us-east-1",
    "invocations": 1000,
    "durationMs": 250,
    "memoryMb": 512,
    "architecture": "x86_64"
  }
}
```

Execute sem argumentos adicionais para carregar o arquivo:

```bash
go run . lambda
```

O custo é estimado separando invocações e computação em GB-segundo, com tarifas On-Demand da região e arquitetura selecionadas. O relatório converte o total de USD para BRL. Não inclui free tier, provisioned concurrency, impostos, créditos ou descontos. [Veja também o exemplo JSON do Lambda](../../assets/examples/aws/lambda/LAMBDA.json).

## Jobs ETL: AWS Glue

Informe o tipo e a quantidade de workers, o número de execuções e a duração média de cada execução. A região é opcional e usa `us-east-1` quando omitida:

```bash
go run . glue --worker-type G.1X --number-of-workers 5 --runs 20 --average-duration-minutes 15 --region us-east-1
```

Os argumentos posicionais também são aceitos nesta ordem: tipo de worker, quantidade de workers, execuções, duração média em minutos e região. Para carregar a entrada de `events/CALCULATOR.json`, configure `service` como `GLUE` e os campos abaixo em `currentResourceSettings`:

```json
{
  "service": "GLUE",
  "currentResourceSettings": {
    "region": "us-east-1",
    "workerType": "G.1X",
    "numberOfWorkers": 5,
    "runs": 20,
    "averageDurationMinutes": 15
  }
}
```

A estimativa consulta a tarifa On-Demand por DPU-hora do grupo `ETL Job run`. Considera workers Spark G e R, duração mínima faturável de um minuto por execução e uso constante da quantidade configurada de workers. Não inclui crawlers, Data Catalog, jobs Python Shell, execução Flex, Glue 6.0+ Gen2/Graviton, free tier, impostos, créditos ou descontos. [Veja também o exemplo JSON do Glue](../../assets/examples/aws/glue/GLUE.json).

## Resultado

Cada execução mostra no terminal a configuração normalizada usada para consultar os preços, independentemente de ter sido fornecida por flags, argumentos posicionais ou `events/CALCULATOR.json`.

A conversão para BRL usa a cotação consultada em tempo de execução.

## Limites atuais

- A consulta EC2 usa On-Demand e filtra por `instanceType`, `regionCode` e `operatingSystem`.
- O endpoint da AWS Pricing API usa `us-east-1`; a região do recurso é configurável nos comandos EC2, S3 e Lambda.
- A estimativa Lambda considera somente o volume informado para a função; não agrega o uso de outras funções da conta.
- A estimativa Glue cobre somente jobs ETL Spark On-Demand no grupo de preço padrão `ETL Job run`.
- Impostos, créditos e descontos não são considerados.
