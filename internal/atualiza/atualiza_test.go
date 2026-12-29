package atualiza

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"quadranba/internal/base"
)

func pacote(t *testing.T, versao string, arqs map[string]string, estraga bool) string {
	c := filepath.Join(t.TempDir(), "p.zip")
	f, _ := os.Create(c)
	z := zip.NewWriter(f)
	m := Manifesto{Produto: "Quadra NBA", Versao: versao, Arquivos: map[string]string{}}
	for n, s := range arqs {
		h := sha256.Sum256([]byte(s))
		m.Arquivos[n] = hex.EncodeToString(h[:])
		if estraga {
			s += "x"
		}
		w, _ := z.Create(n)
		w.Write([]byte(s))
	}
	b, _ := json.Marshal(m)
	w, _ := z.Create("atualizacao.json")
	w.Write(b)
	z.Close()
	f.Close()
	return c
}

func ler(p ...string) string { b, _ := os.ReadFile(filepath.Join(p...)); return string(b) }

func TestAtualizarERetornar(t *testing.T) {
	r := t.TempDir()
	os.MkdirAll(filepath.Join(r, "Dados"), 0o755)
	os.WriteFile(filepath.Join(r, "QuadraNBA.exe"), []byte("v1"), 0o755)
	os.WriteFile(filepath.Join(r, "Dados", "x"), []byte("dados"), 0o644)
	if _, err := Aplicar(pacote(t, "10.0.1", map[string]string{"QuadraNBA.exe": "v2"}, true), r, "10.0.0"); err == nil {
		t.Error("aceitou arquivo alterado")
	}
	if ler(r, "QuadraNBA.exe") != "v1" {
		t.Fatal("falha mudou o programa")
	}
	for _, n := range []string{"../fora.exe", "Dados/x", "Runtime/python.exe", "C:/x"} {
		if _, err := Aplicar(pacote(t, "10.0.1", map[string]string{n: "z"}, false), r, "10.0.0"); err == nil {
			t.Error("aceitou " + n)
		}
	}
	p := pacote(t, "10.0.1", map[string]string{"QuadraNBA.exe": "v2", "LEIA-ME.txt": "novo"}, false)
	if _, err := Aplicar(p, r, "10.0.0"); err != nil {
		t.Fatal(err)
	}
	if ler(r, "QuadraNBA.exe") != "v2" || ler(r, "Dados", "x") != "dados" {
		t.Fatal("atualização incompleta")
	}
	if _, err := Aplicar(p, r, "10.0.1"); err == nil { // repetir a mesma versão
		t.Error("aplicou duas vezes")
	}
	if _, err := Reverter(r); err != nil {
		t.Fatal(err)
	}
	if ler(r, "QuadraNBA.exe") != "v1" {
		t.Error("retorno não restaurou o programa")
	}
}

func TestComparar(t *testing.T) {
	if Comparar("10.0.10", "10.0.9") <= 0 || Comparar("10.0", "10.0.0") != 0 || Comparar("9.9.9", "10.0.0") >= 0 {
		t.Error("ordem de versões errada")
	}
}

func TestComplemento(t *testing.T) {
	r := t.TempDir()
	dados, novos := filepath.Join(r, "Dados"), t.TempDir()
	antigas := []base.Posse{{Jogo: "1", Font: fonteAntiga, O1: 1}, {Jogo: "1", Font: fonteAntiga, O1: 2}, {Jogo: "2", Font: "rotation", O1: 3}}
	certas := []base.Posse{{Jogo: "1", Font: base.FontConferida, O1: 1}, {Jogo: "1", Font: base.FontCorrigida, O1: 9}, {Jogo: "2", Font: "rotation", O1: 3}}
	grava := func(d, ano string, p []base.Posse) {
		os.MkdirAll(filepath.Join(d, ano), 0o755)
		if err := base.Gravar(filepath.Join(d, ano, "posses.parquet"), p); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(d, ano, "manifesto.json"), []byte(d), 0o644)
	}
	for _, a := range []string{"2010", "2024", "2026"} {
		grava(dados, a, antigas)
		grava(novos, a, certas)
		os.WriteFile(filepath.Join(novos, a, "jogadas.parquet"), []byte("novo"), 0o644)
	}
	cam := filepath.Join(r, Complemento)
	if err := GerarComplemento(dados, novos, cam, []string{"jogadas.parquet"}); err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(filepath.Join(dados, "2010"))                   // não instalada
	grava(dados, "2026", append(antigas, base.Posse{Jogo: "3"})) // renovada pelo aplicativo
	n, err := Completar(r, dados, nil)
	if err != nil || n != 1 {
		t.Fatal(n, err)
	}
	p, _ := base.Ler[base.Posse](filepath.Join(dados, "2024", "posses.parquet"))
	if len(p) != 3 || p[0] != certas[0] || p[1] != certas[1] || p[2] != certas[2] || ler(dados, "2024", "jogadas.parquet") != "novo" {
		t.Errorf("temporada mal completada: %+v", p)
	}
	if p, _ := base.Ler[base.Posse](filepath.Join(dados, "2026", "posses.parquet")); len(p) != 4 || ler(dados, "2026", "jogadas.parquet") != "" {
		t.Error("mexeu em uma temporada já renovada")
	}
	if _, err := os.Stat(filepath.Join(dados, "2010")); err == nil {
		t.Error("criou uma temporada que não estava instalada")
	}
	if n, err := Completar(r, dados, nil); n != 0 || err != nil {
		t.Error("o complemento devia ter sido apagado", n, err)
	}
	os.MkdirAll(filepath.Dir(cam), 0o755)
	f, _ := os.Create(cam)
	z := zip.NewWriter(f)
	z.Create("2024/../../fora.parquet")
	z.Close()
	f.Close()
	if _, err := Completar(r, dados, nil); err == nil {
		t.Error("aceitou caminho fora de Dados")
	}
}
