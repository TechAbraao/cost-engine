---
title: Visão geral
slug: /
---

# Cost Engine

O Cost Engine é uma CLI em Go para estimar custos de recursos AWS. Atualmente, calcula instâncias EC2 sob demanda por hora de uso e custos de requisições PUT/GET do S3, apresentando estimativas em USD e BRL. O suporte a AWS Lambda está em desenvolvimento.

## Serviços

| Serviço | CLI | `events/CALCULATOR.json` |
| --- | :---: | :---: |
| EC2 | Sim | Sim |
| S3 (requisições) | Sim | Sim |
| Lambda | Em desenvolvimento | Não |
| Glue | Não | Não |

Veja [instalação e configuração](./installation) e [como usar](./usage).
