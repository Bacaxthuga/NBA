// Comando dados baixa, converte e confere a base histórica.
//
//	go run ./cmd/dados -bruto BRUTO -destino Dados -de 1996 -ate 2026
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"quadranba/internal/atualiza"
	"quadranba/internal/base"
	"quadranba/internal/motor"
)

func atributos(dados, saida string, de, ate int) error {
	f, err := os.Create(saida)
	if err != nil {
		return err
	}
	defer f.Close()
	fmt.Fprintln(f, "ano,jogo,dif,"+strings.Join(motor.NomesAtrib, ","))
	return motor.NovoAcervo(dados).Atributos(de, ate, func(ano int, id string, dif int, x []float64) {
		fmt.Fprintf(f, "%d,%s,%d", ano, id, dif)
		for _, v := range x {
			fmt.Fprintf(f, ",%.6g", v)
		}
		fmt.Fprintln(f)
	})
}

func main() {
	bruto := flag.String("bruto", "bruto", "pasta dos arquivos originais")
	dest := flag.String("destino", "Dados", "pasta de saída")
	de := flag.Int("de", 1996, "primeira temporada (ano de início)")
	ate := flag.Int("ate", 2026, "última temporada (ano de início)")
	baixar := flag.Bool("baixar", false, "baixa o que faltar da fonte pública")
	par := flag.Int("paralelo", 3, "temporadas simultâneas")
	atr := flag.String("atributos", "", "grava as entradas do modelo de previsão neste CSV e termina")
	comp := flag.String("complemento", "", "grava neste ZIP o que mudou em relação a -anterior e termina")
	ant := flag.String("anterior", "", "base da versão anterior, para -complemento")
	flag.Parse()
	if *comp != "" {
		if err := atualiza.GerarComplemento(*ant, *dest, *comp, []string{"jogadas.parquet", "rastreio.parquet", "esforco.parquet", "transacoes.parquet"}); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		return
	}
	if *atr != "" {
		if err := atributos(*dest, *atr, *de, *ate); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		return
	}
	os.MkdirAll(*bruto, 0o755)
	os.MkdirAll(*dest, 0o755)
	sem := make(chan struct{}, *par)
	var wg sync.WaitGroup
	falhou := false
	for t := *ate; t >= *de; t-- {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer func() { <-sem; wg.Done() }()
			if *baixar {
				if err := base.Baixar(context.Background(), *bruto, t, false, func(string) {}); err != nil {
					fmt.Println(t, "download:", err)
				}
			}
			m, err := base.Converter(*bruto, filepath.Join(*dest, strconv.Itoa(t)), t, func(string) {})
			if err == nil {
				err = motor.GravarResumo(*dest, t)
			}
			if err != nil {
				falhou = true
			}
			fmt.Println(base.NomeTemporada(t), "até", m.DadosAte, m.Linhas, "avisos:", m.Avisos, "ausentes:", m.Ausentes, "erro:", err)
		}()
	}
	wg.Wait()
	if falhou {
		os.Exit(1)
	}
}
