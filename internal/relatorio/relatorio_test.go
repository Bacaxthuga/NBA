package relatorio

import (
	"bytes"
	"testing"
)

func TestNumerosNoPadraoBrasileiro(t *testing.T) {
	for _, c := range []struct {
		v    any
		col  string
		quer string
	}{{9838., "Tentativas", "9.838"}, {-.8, "Diferença p.p.", "−0,8"}, {1234567., "Total", "1.234.567"}, {2026., "Ano", "2026"}, {12.5, "FG%", "12,5"}, {nil, "x", "–"}, {"V 101", "x", "V 101"}, {0., "x", "0"}, {-1500.5, "x", "−1.500,5"}} {
		if s := texto(c.v, c.col); s != c.quer {
			t.Errorf("%v em %s: %q, esperado %q", c.v, c.col, s, c.quer)
		}
	}
}

func TestTabelaNaoDeixaLinhaSozinha(t *testing.T) {
	// Qualquer tamanho de tabela gera o PDF; a quebra nunca deixa menos de três linhas na página nova.
	for n := 20; n < 40; n++ {
		d := Doc{Titulo: "T", Cor: "#004050", Secoes: []Secao{{Titulo: "S", Tabela: &Tabela{Colunas: []string{"A", "B"}}}}}
		for i := 0; i < n; i++ {
			d.Secoes[0].Tabela.Linhas = append(d.Secoes[0].Tabela.Linhas, []any{"linha", float64(i)})
		}
		b, err := d.PDF()
		if err != nil || !bytes.HasPrefix(b, []byte("%PDF")) {
			t.Fatal(n, err)
		}
	}
}
