---
title: Arquitetura
---

# Arquitetura

O fluxo do comando EC2 é:

1. `main.go` registra e inicia os comandos Cobra.
2. `cmd/commands/` resolve os argumentos ou carrega `events/CALCULATOR.json`.
3. `internal/validators/` valida as configurações atuais do recurso.
4. `internal/provider/` configura o cliente AWS Pricing.
5. `internal/services/` consulta preços AWS usando os modelos de `internal/schemas/`; para S3, calcula as tarifas de requisições PUT e GET.
6. `internal/calculator/` fornece o carregamento da configuração e a conversão de moeda.
7. O comando apresenta a estimativa no terminal.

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
