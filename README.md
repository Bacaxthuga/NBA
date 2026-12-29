# Quadra NBA

Aplicativo em português para estudar a NBA com dados: arremessos, formações, lesões, previsões, comparações e relatórios, em 31 temporadas (1996–97 a 2026–27). Funciona sem internet no Windows 10 e 11 e no Android. A versão de iPhone está em construção.

## Como é feito
- Motor em Go, com uma API que só atende o próprio aparelho, em porta e endereço sorteados a cada abertura.
- Interface em JavaScript puro, a mesma no computador e no celular.
- Janela nativa em cada sistema: WebView2 no Windows, Java no Android, Swift no iPhone.
- Caderno de SQL e Python, com Pyodide e DuckDB.

## Compilar
Veja [COMPILAR.txt](COMPILAR.txt). O estado do projeto, os testes e os limites estão em [ESTADO.md](ESTADO.md).

A base de dados não está aqui. `go run ./cmd/dados -baixar` monta as temporadas a partir do projeto aberto [sportsdataverse-data](https://github.com/sportsdataverse/sportsdataverse-data). As estatísticas têm origem na NBA e servem apenas para uso pessoal e não comercial.

Projeto pessoal, sem vínculo com a NBA. Nomes e marcas pertencem aos seus donos.
