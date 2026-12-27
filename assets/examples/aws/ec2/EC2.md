# EC2 e AWS Pricing List

## Visão geral

O comando EC2 obtém uma tarifa sob demanda na AWS Price List API e calcula uma estimativa para a quantidade de horas informada. A consulta é feita pelo SDK AWS Go v2, usando credenciais da cadeia padrão do SDK. O cliente do serviço Pricing é configurado na região `us-east-1`.

## Entradas

O comando aceita os parâmetros abaixo:

```text
cost-engine ec2 <instance-type> <hours>
```

- `instance-type`: tipo da instância, por exemplo `m5.large`.
- `hours`: horas de uso, como número decimal não negativo.

Também é possível omitir os argumentos e fornecer os dados em `events/CALCULATOR.json`. Nesse modo, `analysisPeriodHours` informa as horas e `currentResourceSettings` deve conter `region`, `instanceType` e `operatingSystem`. A validação atual exige `region` igual a `us-east-1`.

Exemplo de configuração:

```json
{
	"service": "EC2",
	"analysisPeriodHours": 10,
	"currentResourceSettings": {
		"region": "us-east-1",
		"instanceType": "m5.large",
		"operatingSystem": "Linux"
	}
}
```

## Consulta de preços

O projeto chama `GetProducts` com `ServiceCode` igual a `AmazonEC2` e um filtro `instanceType` do tipo `TERM_MATCH`. A solicitação pede até 10 produtos. Da resposta, o código percorre os termos `OnDemand` e seleciona a primeira dimensão de preço cuja unidade seja `Hrs`; o valor em `USD` é usado como tarifa horária. O SKU do produto selecionado também é exibido.

## Parâmetros de precificação

| Disponível no CLI | Parâmetro | Descrição |
| --- | --- | --- |
| Sim: argumento ou configuração | Tipo da instância (`instanceType`) | Enviado como filtro para a AWS Price List e usado para localizar o produto EC2. |
| Sim: argumento ou configuração | Horas (`hours` / `analysisPeriodHours`) | Multiplicam a tarifa horária para calcular o custo estimado. |
| Parcial: fixo no CLI ou configurado | Região (`region`) | O CLI usa `us-east-1`; no arquivo, o campo é obrigatório e validado como `us-east-1`. É exibido, mas não enviado como filtro do produto. |
| Parcial: configuração | Sistema operacional (`operatingSystem`) | Obrigatório em `currentResourceSettings` e exibido no relatório, mas não enviado como filtro de preço. |
| Fixo: On-Demand | Modelo de compra | O comando percorre termos `OnDemand`; não há opção para selecionar outro modelo. |
| Sim: obtido da resposta | SKU | Identificador do produto escolhido pela consulta; exibido no relatório, não é uma entrada do usuário. |
| Sim: exibe | Conversão de moeda | O total em USD é convertido para BRL usando uma cotação consultada em tempo de execução. |

A estimativa é calculada assim:

```text
custo estimado (USD) = tarifa horária (USD/Hrs) * horas
```

Depois, o total em USD é convertido para BRL consultando a cotação USD/BRL da AwesomeAPI. Essa conversão é separada da consulta à AWS Pricing List.

## Escopo atual

A consulta filtra somente pelo tipo da instância. Embora `region` seja validada e `operatingSystem` seja exigido no arquivo de configuração, esses valores não são enviados como filtros para a AWS Pricing List. O código também usa o primeiro preço horário encontrado, sem paginação dos resultados. Portanto, o valor é uma estimativa básica, não uma cotação completa da configuração da instância.

O cálculo considera apenas o preço horário On-Demand da instância. Não soma armazenamento EBS, transferência de dados, impostos, descontos, Savings Plans ou reservas.
