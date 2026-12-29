package base

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/parquet-go/parquet-go"
)

type linhaTeste struct {
	A  string  `parquet:"a,dict"`
	B  string  `parquet:"b"`
	C  int32   `parquet:"c"`
	D  int64   `parquet:"d"`
	E  float32 `parquet:"e"`
	F  float64 `parquet:"f"`
	G  bool    `parquet:"g"`
	H  int32   `parquet:"h,dict"`
	So string  `parquet:"so_na_leitura"`
}

type linhaGravada struct {
	G bool    `parquet:"g"`
	A string  `parquet:"a,dict"`
	Z int64   `parquet:"sobra"`
	B string  `parquet:"b"`
	C int32   `parquet:"c"`
	D int64   `parquet:"d"`
	E float32 `parquet:"e"`
	F float64 `parquet:"f"`
	H int32   `parquet:"h,dict"`
}

// iguais confere o leitor por colunas contra o leitor geral da biblioteca.
func iguais[T any](t *testing.T, c string) {
	t.Helper()
	r, n, fechar, err := abrir(c)
	if err != nil {
		t.Fatal(err)
	}
	defer fechar()
	f, err := parquet.OpenFile(r, n)
	if err != nil {
		t.Fatal(err)
	}
	a, err := lerColunas[T](f)
	if err != nil {
		t.Errorf("%s: %v", c, err)
		return
	}
	b, err := parquet.Read[T](r, n)
	if err != nil {
		t.Fatal(err)
	}
	if len(a) != len(b) {
		t.Errorf("%s: %d linhas, esperadas %d", c, len(a), len(b))
		return
	}
	for i := range a {
		if !reflect.DeepEqual(a[i], b[i]) && fmt.Sprint(a[i]) != fmt.Sprint(b[i]) { // NaN difere de si mesmo
			t.Errorf("%s, linha %d: %+v, esperado %+v", c, i, a[i], b[i])
			return
		}
	}
}

func TestLerColunas(t *testing.T) {
	c := filepath.Join(t.TempDir(), "a.parquet")
	f, _ := os.Create(c)
	w := parquet.NewGenericWriter[linhaGravada](f, parquet.PageBufferSize(512))
	for g := range 3 { // três grupos, com páginas pequenas
		v := make([]linhaGravada, 700)
		for i := range v {
			v[i] = linhaGravada{i%3 == 0, fmt.Sprintf("t%d%d", i%7, g), 9, fmt.Sprint("livre ", i), int32(-i), int64(i) << 40, float32(i) / 3, float64(i) / 7, int32(i % 5)}
		}
		w.Write(v)
		w.Flush()
	}
	w.Close()
	f.Close()
	iguais[linhaTeste](t, c)
	r, n, fechar, _ := abrir(c)
	defer fechar()
	p, _ := parquet.OpenFile(r, n)
	if _, err := lerColunas[struct {
		C int64 `parquet:"c"`
	}](p); !errors.Is(err, errForma) {
		t.Error("tipo trocado aceito:", err)
	}
	if v, err := Ler[struct {
		C *int32 `parquet:"c,optional"`
	}](c); err != nil || len(v) != 2100 || *v[5].C != -5 {
		t.Error("o leitor geral deixou de atender:", err)
	}
	// Dicionários de cada grupo dividem os textos.
	v, _ := Ler[linhaTeste](c)
	if v[7].A != v[0].A || v[1400].A != "t02" {
		t.Error("textos trocados", v[0].A, v[7].A, v[1400].A)
	}
}

// Com QUADRA_DADOS, confere todas as tabelas de todas as temporadas.
func TestLerColunasDaBase(t *testing.T) {
	pasta := os.Getenv("QUADRA_DADOS")
	if pasta == "" {
		t.Skip("defina QUADRA_DADOS")
	}
	for _, ano := range Instaladas(pasta) {
		t.Run(fmt.Sprint(ano), func(t *testing.T) {
			t.Parallel()
			p := func(n string) string { return filepath.Join(pasta, fmt.Sprint(ano), n+".parquet") }
			iguais[Jogo](t, p("jogos"))
			iguais[Atuacao](t, p("atuacoes"))
			iguais[Arremesso](t, p("arremessos"))
			iguais[Posse](t, p("posses"))
			iguais[Lance](t, p("lances"))
			iguais[Jogador](t, p("jogadores"))
			iguais[Equipe](t, p("equipes"))
			iguais[Impacto](t, p("impacto"))
			iguais[Lesao](t, p("lesoes"))
			iguais[Oficial](t, p("arbitros"))
			iguais[Tecnico](t, p("tecnicos"))
			iguais[Escolha](t, p("draft"))
			iguais[Confronto](t, p("confrontos"))
			iguais[Jogada](t, p("jogadas"))
			iguais[Rastreio](t, p("rastreio"))
			iguais[Esforco](t, p("esforco"))
		})
	}
}
