package motor

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"quadranba/internal/base"
)

// Os resumos das temporadas que ficam fora do pacote leve do celular mantêm
// carreiras, recordes, draft e campeões iguais aos da base inteira.
func TestPacoteLeveMantemAHistoria(t *testing.T) {
	a := acervo(t, 2026)
	if len(a.Instaladas()) != 2026-base.PrimeiraTemporada+1 {
		t.Skip("precisa das 31 temporadas")
	}
	leve := NovoAcervo(t.TempDir())
	for _, ano := range a.Instaladas() {
		de, para := filepath.Join(a.Pasta, itoa(ano)), filepath.Join(leve.Pasta, itoa(ano))
		nomes := []string{"resumo.parquet", "draft.parquet", "jogos.parquet", "equipes.parquet"}
		if ano >= 2025 {
			nomes = append(nomes, "manifesto.json")
		}
		os.MkdirAll(para, 0o755)
		for _, n := range nomes {
			b, err := os.ReadFile(filepath.Join(de, n))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(para, n), b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	if v := leve.Instaladas(); !reflect.DeepEqual(v, []int{2026, 2025}) {
		t.Fatal(v)
	}
	if c := leve.Carreiras(); c.Falta(2026) || len(c.Draft) != len(a.Carreiras().Draft) {
		t.Fatal("faltou resumo ou draft", len(c.Draft))
	}
	if !reflect.DeepEqual(a.Recordes("pts", "total", "carreira", base.Regular, 0, 2026), leve.Recordes("pts", "total", "carreira", base.Regular, 0, 2026)) {
		t.Fatal("recordes diferentes")
	}
	if !reflect.DeepEqual(a.Campeoes(""), leve.Campeoes("")) {
		t.Fatal("campeões diferentes")
	}
	os.Remove(filepath.Join(leve.Pasta, "2003", "resumo.parquet"))
	leve.Esquecer(2026)
	if c := leve.Carreiras(); !c.Falta(2026) || c.Falta(2003) {
		t.Fatal("a falta de 2003–04 precisa aparecer só depois dela")
	}
}

// Até 2000–01 o código do jogo não diz a rodada: a final sai do último jogo.
func TestCampeoes(t *testing.T) {
	a := acervo(t, 1996, 2000, 2025)
	quer := map[int][3]string{1996: {"Chicago Bulls", "Utah Jazz", "4–2"}, 2000: {"Los Angeles Lakers", "Philadelphia 76ers", "4–1"}, 2015: {"Cleveland Cavaliers", "Golden State Warriors", "4–3"}}
	for _, c := range a.Campeoes("") {
		if q, ok := quer[c.Ano]; ok && q != [3]string{c.Time, c.Vice, c.Placar} {
			t.Errorf("%d: %+v", c.Ano, c)
		}
		if c.Ano == 2026 {
			t.Error("a temporada em curso ainda não tem campeão")
		}
		delete(quer, c.Ano)
	}
	if len(quer) > 0 {
		t.Error("faltou", quer)
	}
}

func TestErasUsaOIndicadorPedido(t *testing.T) {
	a := acervo(t, 2025)
	for _, m := range MetricasEras {
		for i, x := range a.Eras(m, 1000, 2026) {
			v := f64(x.V)
			if i > 20 {
				break
			}
			if s := Soma(a.Carreiras().anualDe(x.PID, x.Ano)); math.Abs(v-metricaAnual(&s, m)) > .001 || (m == "ts" || m == "fg3p") && (v < 30 || v > 80) {
				t.Fatalf("%s: %+v", m, x)
			}
		}
	}
}

func (c *Carreiras) anualDe(pid int64, ano int) Soma {
	for _, x := range c.Anuais(pid, ano) {
		if x.Ano == ano {
			return x.S
		}
	}
	return Soma{}
}
