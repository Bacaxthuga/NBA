package base

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestBaixarComFalha(t *testing.T) {
	n := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		switch {
		case r.URL.Path == "/nada.parquet":
			http.NotFound(w, r)
		case r.URL.Path == "/html.parquet":
			w.Write([]byte("<html>erro</html>"))
		case n == 1:
			w.Header().Set("Content-Length", "100") // conexão cai no meio
			w.Write([]byte("PAR1metade"))
		default:
			w.Write([]byte("PAR1completo"))
		}
	}))
	defer s.Close()
	d := filepath.Join(t.TempDir(), "a.parquet")
	os.WriteFile(d, []byte("PAR1antigo"), 0o644)
	if err := tentar(context.Background(), s.URL+"/a.parquet", d); err == nil {
		t.Error("aceitou download incompleto")
	}
	if b, _ := os.ReadFile(d); string(b) != "PAR1antigo" {
		t.Error("a falha estragou o arquivo anterior")
	}
	if err := BaixarArquivo(context.Background(), s.URL+"/a.parquet", d); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(d); string(b) != "PAR1completo" {
		t.Error("não retomou")
	}
	if tentar(context.Background(), s.URL+"/html.parquet", d) == nil || tentar(context.Background(), s.URL+"/nada.parquet", d) != ErrNaoExiste {
		t.Error("resposta inválida aceita")
	}
	ctx, c := context.WithCancel(context.Background())
	c()
	if BaixarArquivo(ctx, s.URL+"/a.parquet", d) == nil {
		t.Error("ignorou o cancelamento")
	}
}

func TestImpedirPerda(t *testing.T) {
	d := t.TempDir()
	GravarJSON(filepath.Join(d, "manifesto.json"), Manifesto{Linhas: map[string]int{"atuacoes": 1000, "arremessos": 1000, "posses": 1000}})
	if impedirPerda(d, Manifesto{Linhas: map[string]int{"atuacoes": 500, "arremessos": 1000, "posses": 1000}}) == nil {
		t.Error("aceitou base menor")
	}
	if err := impedirPerda(d, Manifesto{Linhas: map[string]int{"atuacoes": 1010, "arremessos": 1000, "posses": 1000}}); err != nil {
		t.Error(err)
	}
}

func TestZonas(t *testing.T) {
	for _, c := range []struct {
		x, y, v int
		z       string
	}{{0, 0, 2, "Área restrita"}, {0, 245, 3, "Topo de 3"}, {-230, 10, 3, "Canto de 3 esq."}, {230, 10, 3, "Canto de 3 dir."}} {
		if z := ZonaDe(c.x, c.y, c.v, true); z != c.z {
			t.Errorf("(%d,%d) = %q, esperado %q", c.x, c.y, z, c.z)
		}
	}
}
