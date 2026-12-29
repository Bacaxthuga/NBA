package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"quadranba/internal/loja"
	"quadranba/internal/motor"
	"quadranba/internal/tarefas"
)

func TestNomeLimpo(t *testing.T) {
	for a, b := range map[string]string{
		"tabela.csv":                      "tabela.csv",
		`..\..\Windows\x.png`:             "_.._Windows_x.png",
		"a/b:c?.PDF":                      "a_b_c_.pdf",
		"nul.txt":                         "_nul.txt",
		"COM1.csv":                        "_COM1.csv",
		".csv":                            "_.csv",
		"programa.exe":                    "",
		"x.png.lnk":                       "",
		"sem extensão":                    "",
		"São Paulo × LAL .json":           "São Paulo × LAL.json",
		strings.Repeat("a", 300) + ".svg": strings.Repeat("a", 120) + ".svg",
	} {
		if r := nomeLimpo(a); r != b {
			t.Errorf("%q deu %q, quer %q", a, r, b)
		}
	}
}

func TestSalvarArquivo(t *testing.T) {
	d, visto := t.TempDir(), ""
	a := &App{Baixados: func() (string, error) { return d, nil }, Mostrar: func(p string) error { visto = p; return nil }}
	os.WriteFile(filepath.Join(d, "x.csv"), []byte("antigo"), 0o644)
	var p string
	for _, n := range []string{"x (2).csv", "x (3).csv"} {
		v, err := a.salvarArquivo(httptest.NewRequest("POST", "/api/arquivos?nome=x.csv", strings.NewReader("novo")))
		if err != nil || v.(map[string]string)["nome"] != n {
			t.Fatal(v, err)
		}
		p = v.(map[string]string)["caminho"]
		if b, _ := os.ReadFile(p); string(b) != "novo" {
			t.Fatalf("conteúdo %q", b)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(d, "x.csv")); string(b) != "antigo" {
		t.Error("substituiu um arquivo que já existia")
	}
	if l, _ := os.ReadDir(d); len(l) != 3 {
		t.Error("sobrou arquivo temporário", l)
	}
	mostrar := func(c string) error {
		_, err := a.mostrarArquivo(httptest.NewRequest("POST", "/", strings.NewReader(`{"caminho":"`+filepath.ToSlash(c)+`"}`)))
		return err
	}
	if err := mostrar(filepath.Join(d, "x.csv")); err == nil || visto != "" {
		t.Error("abriu um arquivo que não foi salvo pela sessão")
	}
	if filepath.Separator == '/' {
		if err := mostrar(p); err != nil || visto != p {
			t.Error(err, visto)
		}
	}
	a.Baixados = func() (string, error) { return filepath.Join(d, "não existe"), nil }
	_, err := a.salvarArquivo(httptest.NewRequest("POST", "/api/arquivos?nome=x.csv", strings.NewReader("y")))
	if err == nil || strings.Contains(err.Error(), d) {
		t.Error("deveria falhar sem mostrar o caminho:", err)
	}
	a.Baixados = nil
	if _, err := a.salvarArquivo(httptest.NewRequest("POST", "/api/arquivos?nome=x.csv", strings.NewReader("y"))); err == nil {
		t.Error("fora da janela, não deveria gravar")
	}
}

func TestPausarERetomar(t *testing.T) {
	l, err := loja.Abrir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer l.DB.Close()
	ac := motor.NovoAcervo(t.TempDir())
	a := &App{Loja: l, Acervo: ac, Agenda: tarefas.Nova(l, ac, "teste"), UI: fstest.MapFS{"index.html": {Data: []byte("oi")}}}
	u, s, err := a.Ouvir(context.Background(), 0)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second}
	ler := func() error {
		r, err := c.Get(u)
		if err == nil {
			r.Body.Close()
		}
		return err
	}
	for i := 0; i < 3; i++ {
		if err := ler(); err != nil {
			t.Fatal("aberto:", err)
		}
		a.Pausar()
		a.Pausar()
		if ler() == nil {
			t.Fatal("a porta continuou aberta na pausa")
		}
		if err := a.Retomar(); err != nil {
			t.Fatal(err)
		}
		if err := a.Retomar(); err != nil {
			t.Fatal(err)
		}
	}
}
