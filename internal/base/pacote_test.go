package base

import (
	"archive/zip"
	"io"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestPacote(t *testing.T) {
	type linha struct {
		N int64 `parquet:"n"`
	}
	d, raiz := t.TempDir(), t.TempDir()
	grava := func(p string, n int64) {
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := Gravar(p, []linha{{n}, {n + 1}}); err != nil {
			t.Fatal(err)
		}
	}
	monta := func(m uint16) string {
		z := filepath.Join(d, "p.apk")
		f, _ := os.Create(z)
		w := zip.NewWriter(f)
		grava(filepath.Join(d, "x.parquet"), 7)
		for n, src := range map[string]string{"assets/dados/2024/x.parquet": filepath.Join(d, "x.parquet"), "assets/dados/2024/manifesto.json": "", "classes.dex": ""} {
			g, _ := w.CreateHeader(&zip.FileHeader{Name: n, Method: m})
			if src == "" {
				io.WriteString(g, `{"dadosAte":"2025-06-01"}`)
				continue
			}
			b, _ := os.ReadFile(src)
			g.Write(b)
		}
		w.Close()
		f.Close()
		return z
	}
	defer func() { pacoteAb = nil }()
	if err := UsarPacote(monta(zip.Deflate), "assets/dados/", raiz); err == nil {
		t.Fatal("aceitou temporada comprimida")
	}
	if err := UsarPacote(monta(zip.Store), "assets/dados/", raiz); err != nil {
		t.Fatal(err)
	}
	x := filepath.Join(raiz, "2024", "x.parquet")
	if v, err := Ler[linha](x); err != nil || len(v) != 2 || v[0].N != 7 {
		t.Fatal(v, err)
	}
	if m, err := LerManifesto(filepath.Join(raiz, "2024")); err != nil || m.DadosAte != "2025-06-01" {
		t.Fatal(m, err)
	}
	if a := Instaladas(raiz); len(a) != 1 || a[0] != 2024 {
		t.Fatal(a)
	}
	if _, err := Ler[linha](filepath.Join(raiz, "2024", "../../classes.dex")); err == nil {
		t.Fatal("saiu da pasta de temporadas")
	}
	// a temporada baixada passa a valer
	grava(x, 90)
	os.WriteFile(filepath.Join(raiz, "2024", "manifesto.json"), []byte(`{"dadosAte":"2026-01-01"}`), 0o644)
	if v, _ := Ler[linha](x); v[0].N != 90 {
		t.Fatal("ainda lê do pacote", v)
	}
	if a := Instaladas(raiz); len(a) != 1 {
		t.Fatal(a)
	}
}

func TestLerTrechoEUnificar(t *testing.T) {
	type linha struct {
		J string `parquet:"j,dict"`
		N int64  `parquet:"n"`
	}
	var v []linha
	for i := range 5000 {
		v = append(v, linha{string(rune('A' + i/100%26)), int64(i)})
	}
	p := filepath.Join(t.TempDir(), "x.parquet")
	if err := Gravar(p, v); err != nil {
		t.Fatal(err)
	}
	x, err := LerTrecho[linha](p, 4321, 200)
	if err != nil || len(x) != 200 || x[0] != v[4321] || x[199] != v[4520] {
		t.Fatal(err, x[:1])
	}
	if x, err := LerTrecho[linha](p, 4900, 100); err != nil || x[99] != v[4999] {
		t.Fatal("fim do arquivo", err)
	}
	if y, err := Ler[linha](p); err != nil || !slices.Equal(y, v) {
		t.Fatal("conteúdo mudou", err)
	}
}
