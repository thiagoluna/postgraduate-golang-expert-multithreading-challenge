# Desafio Multithreading (BrasilAPI x ViaCEP)

Projeto de pós-graduação do desafio de Go que consulta um CEP em duas APIs ao mesmo tempo e exibe apenas a resposta mais rápida.

Conceitos utilizados:

- Goroutines
- Channels
- Select
- Context com timeout
- Package `net/http`

## Como funciona

- O programa dispara duas goroutines, uma para cada API:
  - BrasilAPI: `https://brasilapi.com.br/api/cep/v1/{cep}`
  - ViaCEP: `http://viacep.com.br/ws/{cep}/json/`
- Cada goroutine envia o resultado para o seu próprio channel.
- O `select` aguarda o primeiro channel que receber uma resposta, exibe o endereço e qual API respondeu. A resposta mais lenta é descartada.
- Se nenhuma API responder em **1 segundo**, é exibido um erro de timeout.

## Requisitos

- Go instalado (versão 1.20+ recomendada)

## Como rodar

No terminal, entre na pasta do projeto:

```bash
cd postgraduate-golang-expert-multithreading-challenge
```

Execute informando o CEP como parâmetro (com ou sem hífen):

```bash
go run main.go 01153000
```

Se nenhum CEP for informado, é usado o CEP padrão `01153000`:

```bash
go run main.go
```

## Exemplo de saída

```
API: BrasilAPI
CEP: 01153000
Rua: Rua Vitorino Carmilo
Bairro: Barra Funda
Cidade: São Paulo
UF: SP
```

ou

```
API: ViaCEP
CEP: 01153-000
Rua: Rua Vitorino Carmilo
Bairro: Barra Funda
Cidade: São Paulo
UF: SP
```

Em caso de timeout:

```
Erro: timeout - nenhuma API respondeu em 1s
```

## Como testar

- **Resposta mais rápida:** rode o comando algumas vezes. A API exibida pode variar, pois depende de qual respondeu primeiro.
- **Timeout:** altere a constante `timeout` em `main.go` para um valor bem pequeno (por exemplo `1 * time.Millisecond`) e rode novamente. Também é possível testar desconectando a internet.
- **CEP inexistente:** rode com um CEP que não existe (por exemplo `go run main.go 00000000`). As duas APIs retornam erro, que é exibido no log, e ao final é exibido o erro de timeout.
