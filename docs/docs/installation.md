---
title: Instalação
---

# Instalação

## Requisitos

- Go 1.27 ou superior
- Credenciais AWS com acesso à AWS Price List API

Para executar o site de documentação localmente, também é necessário Node.js 18 ou superior e npm.

## Baixar o projeto

```bash
git clone https://github.com/TechAbraao/aws-cost-simulator.git
cd aws-cost-simulator
go mod tidy
```

## Configurar credenciais AWS

Use um perfil configurado pelo AWS CLI:

```bash
aws configure
```

Ou configure as variáveis de ambiente:

```bash
export AWS_ACCESS_KEY_ID="sua-access-key"
export AWS_SECRET_ACCESS_KEY="sua-secret-key"
export AWS_REGION="us-east-1"
```

O cliente da AWS Pricing API do projeto usa `us-east-1`.

## Documentação local

```bash
make docs-install
make docs
```

O servidor Docusaurus fica disponível em `http://localhost:3000`.
