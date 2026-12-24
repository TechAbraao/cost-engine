# Diretrizes do projeto

## Simplicidade e legibilidade

- Escreva código simples, direto e fácil de entender por pessoas.
- Prefira nomes claros e funções pequenas com uma responsabilidade bem definida.
- Evite abstrações, indireções e otimizações prematuras quando uma solução simples resolver o problema.
- Não use construções "espertas" que dificultem a leitura; deixe a intenção explícita.
- Comente apenas quando for necessário explicar uma decisão ou comportamento que não seja óbvio.
- Siga a formatação idiomática de Go usando `gofmt`.
- Mantenha o README objetivo: priorize instalação, configuração, exemplos de uso e limitações relevantes; evite explicações repetidas ou detalhes óbvios. Além disso, evite destacar as limitações do projeto.

## Validação

- Ao alterar código, execute os testes relacionados ou `go test ./...` quando apropriado.
- Mantenha os testes no diretório `tests/`.

## Arquitetura e organização dos diretórios

Mantenha os arquivos nos diretórios correspondentes às responsabilidades existentes:

1. `main.go`: ponto de entrada; registra os comandos e inicia a aplicação.
2. `cmd/`: configuração do comando raiz da CLI.
3. `cmd/commands/`: comandos Cobra, leitura dos argumentos e coordenação do fluxo da CLI.
4. `internal/validators/`: validação de configurações de entrada, como os campos de `currentResourceSettings`.
5. `internal/provider/`: criação e configuração de clientes para APIs externas, incluindo clientes AWS.
6. `internal/services/`: operações por serviço AWS e consultas de preço; recebe clientes de API e usa os modelos necessários.
7. `internal/schemas/`: structs que representam os dados JSON consumidos ou produzidos pelas integrações.
8. `internal/calculator/`: carregamento do `CALCULATOR.json`, cálculos e conversões auxiliares.
9. `tests/`: testes automatizados do projeto.
10. `assets/`: arquivos de exemplo e outros recursos estáticos.

Siga o fluxo da aplicação nesta ordem: `main.go` → `cmd/` → `cmd/commands/` → validação em `internal/validators/` → cliente de `internal/provider/` → operação em `internal/services/` usando os modelos de `internal/schemas/` → cálculos auxiliares em `internal/calculator/` → apresentação do resultado pela CLI.

Ao adicionar uma funcionalidade, prefira estender o diretório cuja responsabilidade corresponde à mudança. Não mova arquivos entre camadas nem crie novos diretórios sem necessidade arquitetural clara.

## Documentação

- Sempre que um agente alterar comandos da CLI, opções, configurações ou comportamento do projeto, revise a documentação em `docs/` e atualize-a para corresponder ao comportamento implementado.
- Mantenha a documentação objetiva, clara e alinhada ao código; não documente opções ou recursos que ainda não existem.