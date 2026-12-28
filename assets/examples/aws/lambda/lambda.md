# AWS Lambda

O suporte a AWS Lambda está em desenvolvimento. O arquivo [LAMBDA.json](./LAMBDA.json) é uma referência dos parâmetros planejados e ainda não pode ser usado pelo comando `lambda` nem pelo `events/CALCULATOR.json`.

| Campo | Descrição |
| --- | --- |
| `region` | Região AWS usada na estimativa. |
| `invocations` | Quantidade de invocações no período. |
| `durationMs` | Duração média da execução, em milissegundos. |
| `memoryMb` | Memória configurada para a função, em megabytes. |
| `architecture` | Arquitetura configurada, como `x86_64`. |
