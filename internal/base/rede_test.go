package base

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestFalhaRede(t *testing.T) {
	ant := Cliente
	defer func() { Cliente = ant }()
	seguro := httptest.NewTLSServer(http.NotFoundHandler())
	defer seguro.Close()
	pare := make(chan bool)
	lento := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { <-pare }))
	defer lento.Close()
	defer close(pare)
	fechado := httptest.NewServer(http.NotFoundHandler())
	fechado.Close()
	Cliente = &http.Client{Timeout: 400 * time.Millisecond, Transport: &http.Transport{}}
	for u, quer := range map[string]string{
		"http://endereco-que-nao-existe.invalid/a": "sem conexão com a internet",
		seguro.URL:  "certificado",
		lento.URL:   "demorou demais",
		fechado.URL: "a conexão com 127.0.0.1 falhou",
	} {
		err := tentar(context.Background(), u, filepath.Join(t.TempDir(), "x"))
		if err == nil || !strings.Contains(err.Error(), quer) || strings.Contains(err.Error(), "http") {
			t.Errorf("%s: %v", quer, err)
		}
	}
}

type rota func(*http.Request) (*http.Response, error)

func (f rota) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestBaixarVarios(t *testing.T) {
	ant := Cliente
	defer func() { Cliente = ant }()
	var juntos, pico, total atomic.Int32
	resp := func(cod int, c string) *http.Response {
		return &http.Response{StatusCode: cod, Body: io.NopCloser(strings.NewReader(c)), ContentLength: int64(len(c)), Header: http.Header{}}
	}
	Cliente = &http.Client{Transport: rota(func(r *http.Request) (*http.Response, error) {
		n := juntos.Add(1)
		defer juntos.Add(-1)
		for p := pico.Load(); n > p && !pico.CompareAndSwap(p, n); p = pico.Load() {
		}
		total.Add(1)
		time.Sleep(3 * time.Millisecond)
		if strings.Contains(r.URL.Path, "officials") {
			return resp(404, ""), nil
		}
		return resp(200, "PAR1x"), nil
	})}
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, Tabelas[0].Arquivo(2024)), []byte("PAR1antes"), 0o644)
	ult := ""
	if err := Baixar(context.Background(), d, 2024, false, func(s string) { ult = s }); err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, x := range Tabelas {
		if x.Desde <= 2024 {
			n++
		}
	}
	a, _ := os.ReadDir(d)
	if int(total.Load()) != n-1 || len(a) != n-1 || pico.Load() < 2 || pico.Load() > Simultaneos {
		t.Errorf("pedidos %d, arquivos %d, ao mesmo tempo %d", total.Load(), len(a), pico.Load())
	}
	if b, _ := os.ReadFile(filepath.Join(d, Tabelas[0].Arquivo(2024))); string(b) != "PAR1antes" || !strings.Contains(ult, "de") {
		t.Errorf("não retomou: %s %q", b, ult)
	}
	// Um essencial que falha encerra tudo, sem esperar os demais.
	Cliente = &http.Client{Transport: rota(func(r *http.Request) (*http.Response, error) {
		if strings.Contains(r.URL.Path, "nba_stats_schedules") {
			return resp(404, ""), nil
		}
		<-r.Context().Done()
		return nil, r.Context().Err()
	})}
	if err := Baixar(context.Background(), t.TempDir(), 2024, false, func(string) {}); !errors.Is(err, ErrNaoExiste) || !strings.Contains(err.Error(), "calendario") {
		t.Error(err)
	}
}
