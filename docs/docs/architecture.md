---
title: Arquitetura
---

# Arquitetura

O fluxo do comando EC2 é:

1. `main.go` registra e inicia os comandos Cobra.
2. `cmd/commands/` recebe os argumentos da CLI e coordena o fluxo do comando.
3. `internal/services/` resolve a entrada do serviço, incluindo argumentos ou `events/CALCULATOR.json`.
4. `internal/validators/` valida as configurações atuais do recurso.
5. `internal/provider/` configura o cliente AWS Pricing.
6. `internal/services/` consulta preços AWS usando os modelos de `internal/schemas/`; para S3, calcula as tarifas de requisições PUT e GET.
7. `internal/calculator/` fornece o carregamento da configuração e a conversão de moeda.
8. O comando apresenta a estimativa no terminal.

## Diretórios principais

| Diretório | Responsabilidade |
| --- | --- |
| `cmd/` | Comando raiz da CLI |
| `cmd/commands/` | Comandos e fluxo da CLI |
| `internal/validators/` | Validação de configurações |
| `internal/provider/` | Clientes de APIs externas |
| `internal/services/` | Consultas por serviço AWS |
| `internal/schemas/` | Estruturas dos dados integrados |
| `internal/calculator/` | Configurações e cálculos auxiliares |
| `tests/` | Testes automatizados |
| `assets/` | Exemplos e recursos estáticos |
