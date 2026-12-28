# AWS Lambda e AWS Pricing List

## Visão geral

O comando estima o custo On-Demand do Lambda a partir do número de invocações, duração média faturável e memória configurada. Região e arquitetura determinam as tarifas consultadas na AWS Price List API. O endpoint do serviço Pricing permanece em `us-east-1`.

## Entradas

```text
cost-engine lambda --invocations <count> --duration-ms <milliseconds> --memory-mb <megabytes> [--region <region>] [--architecture <x86_64|arm64>]
```

- `--invocations`: quantidade inteira não negativa de invocações no período estimado.
- `--duration-ms`: duração média faturável por invocação, em milissegundos, como número não negativo.
- `--memory-mb`: memória configurada para a função, como inteiro entre 128 e 10240 MB.
- `--region`: região AWS do recurso; opcional, padrão `us-east-1`.
- `--architecture`: arquitetura `x86_64` ou `arm64`; opcional, padrão `x86_64`.

Exemplo com flags:

```bash
go run . lambda --invocations 1000 --duration-ms 250 --memory-mb 512 --region us-east-1 --architecture x86_64
```

Os argumentos posicionais também são aceitos na ordem invocações, duração, memória, região e arquitetura: `go run . lambda 1000 250 512`.

## Usando `events/CALCULATOR.json`

Defina `service` como `LAMBDA` e configure `currentResourceSettings` com os campos obrigatórios `invocations`, `durationMs` e `memoryMb`. Região e arquitetura podem ser omitidas:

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

Execute `go run . lambda` sem argumentos para carregar esse arquivo. O exemplo completo também está em [LAMBDA.json](./LAMBDA.json).

## Cálculo

A computação faturável em GB-segundo é calculada por:

```text
invocations * (durationMs / 1000) * (memoryMb / 1024)
```

O custo separa a cobrança por invocações da cobrança por computação. A tarifa de duração usa o grupo correspondente à arquitetura (`x86_64` ou `arm64`); faixas pagas da Price List são aplicadas progressivamente. O total em USD é convertido para BRL usando a cotação consultada em tempo de execução.

## Escopo

A estimativa não desconta free tier e não inclui provisioned concurrency, impostos, créditos ou descontos. Ela usa o volume informado para este cálculo e não agrega o consumo de outras funções Lambda da conta.
