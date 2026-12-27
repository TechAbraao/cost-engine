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

Também é possível omitir os argumentos e fornecer os dados em `CALCULATOR.json`. Nesse modo, `analysisPeriodHours` informa as horas e `currentResourceSettings` deve conter `region`, `instanceType` e `operatingSystem`. A validação atual exige `region` igual a `us-east-1`.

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

A estimativa é calculada assim:

```text
custo estimado (USD) = tarifa horária (USD/Hrs) * horas
```

Depois, o total em USD é convertido para BRL consultando a cotação USD/BRL da AwesomeAPI. Essa conversão é separada da consulta à AWS Pricing List.

## Escopo atual

A consulta filtra somente pelo tipo da instância. Embora `region` seja validada e `operatingSystem` seja exigido no arquivo de configuração, esses valores não são enviados como filtros para a AWS Pricing List. O código também usa o primeiro preço horário encontrado, sem paginação dos resultados. Portanto, o valor é uma estimativa básica, não uma cotação completa da configuração da instância.

O cálculo considera apenas o preço horário On-Demand da instância. Não soma armazenamento EBS, transferência de dados, impostos, descontos, Savings Plans ou reservas.
