package base

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/parquet-go/parquet-go"
)

// As colunas são lidas só quando pedidas; pular lotes inteiros, valores nulos
// e mais de um grupo de linhas não pode desalinhar as linhas.
func TestPercorrerSobDemanda(t *testing.T) {
	type linha struct {
		N     int64    `parquet:"n"`
		Texto string   `parquet:"texto,dict"`
		Valor *float64 `parquet:"valor,optional"`
		Resto string   `parquet:"resto"`
	}
	cam := filepath.Join(t.TempDir(), "x.parquet")
	f, err := os.Create(cam)
	if err != nil {
		t.Fatal(err)
	}
	w := parquet.NewGenericWriter[linha](f, parquet.MaxRowsPerRowGroup(5000), parquet.PageBufferSize(700))
	const total = 12345
	nome := []string{"a", "bb", "ccc"}
	for i := range int64(total) {
		l := linha{N: i, Texto: nome[i%3], Resto: "não usada"}
		if i%4 != 0 {
			v := float64(i) / 2
			l.Valor = &v
		}
		if _, err := w.Write([]linha{l}); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	f.Close()

	i, lidos := int64(0), 0
	err = Percorrer(cam, []string{"n", "texto", "valor"}, func(l Linha) {
		if l.I("n") != i {
			t.Fatalf("linha %d trouxe n=%d", i, l.I("n"))
		}
		// "valor" só é pedida num trecho no meio e no fim, e "texto" em linhas salteadas
		if (i > 3000 && i < 3100) || i > 11000 {
			lidos++
			if tem := l.Tem("valor"); tem != (i%4 != 0) || (tem && l.F("valor") != float64(i)/2) {
				t.Fatalf("linha %d: valor %v %v", i, tem, l.F("valor"))
			}
		}
		if i%1700 == 5 && l.S("texto") != nome[i%3] {
			t.Fatalf("linha %d: texto %q", i, l.S("texto"))
		}
		i++
	})
	if err != nil || i != total || lidos == 0 {
		t.Fatalf("%v, %d linhas, %d lidas", err, i, lidos)
	}
}
