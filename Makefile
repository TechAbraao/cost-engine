.DEFAULT_GOAL := help
.PHONY: help build docs-install docs docs-build

help:
	@echo "Comandos disponíveis:"
	@echo "  make help         Mostra esta ajuda"
	@echo "  make build        Compila o binário em ./bin"
	@echo "  make docs-install Instala as dependências do Docusaurus"
	@echo "  make docs         Inicia o servidor local da documentação"
	@echo "  make docs-build   Gera a documentação para produção"

build:
	mkdir -p ./bin
	go build -o ./bin/cost-engine .

docs-install:
	cd docs && npm install

docs:
	cd docs && npm run start

docs-build:
	cd docs && npm run build
