---
title: Visão geral
slug: /
---

# Cost Engine

O Cost Engine é uma CLI em Go para estimar custos de recursos AWS. Calcula instâncias EC2 sob demanda por hora de uso, requisições PUT/GET do S3 e custos de invocações e duração do AWS Lambda, apresentando estimativas em USD e BRL.

## Serviços

| Serviço | CLI | `events/CALCULATOR.json` |
| --- | :---: | :---: |
| EC2 | Sim | Sim |
| S3 (requisições) | Sim | Sim |
| Lambda | Sim | Sim |
| Glue | Não | Não |

Veja [instalação e configuração](./installation) e [como usar](./usage).
