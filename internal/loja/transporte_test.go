package loja

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLevarParaOutroAparelho(t *testing.T) {
	a, err := Abrir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer a.DB.Close()
	a.DefinirPref("tema", "escuro")
	a.SalvarDoc("notas", "jogador/1", json.RawMessage(`{"texto":"olá"}`))
	a.DB.Exec(`INSERT INTO capturas(jogo,janela,criada,inicio,antecedencia,modelo,corte,chance,pc,pf,dados) VALUES('1','24h','x','y',60,'m','c',0.5,100,99,'{}')`)
	a.DB.Exec(`CREATE TRIGGER intruso AFTER INSERT ON preferencias BEGIN DELETE FROM documentos; END`)
	n, err := a.Backup("transporte")
	if err != nil {
		t.Fatal(err)
	}
	arq, _ := os.ReadFile(filepath.Join(a.Pasta, "Backups", n))

	pb := t.TempDir()
	b, err := Abrir(pb)
	if err != nil {
		t.Fatal(err)
	}
	b.DefinirPref("tema", "claro")
	nome, err := b.Receber(bytes.NewReader(arq))
	if err != nil {
		t.Fatal(err)
	}
	if err := b.PrepararRestauracao(nome); err != nil {
		t.Fatal(err)
	}
	b.DB.Close()
	b, err = Abrir(pb)
	if err != nil {
		t.Fatal(err)
	}
	defer b.DB.Close()
	var tema string
	b.Pref("tema", &tema)
	d, err := b.Doc("notas", "jogador/1")
	if tema != "escuro" || err != nil || !strings.Contains(string(d.Dados), "olá") {
		t.Fatal("dados não chegaram:", tema, d, err)
	}
	var caps, gat int
	b.DB.QueryRow("SELECT count(*) FROM capturas").Scan(&caps)
	b.DB.QueryRow("SELECT count(*) FROM sqlite_schema WHERE name='intruso'").Scan(&gat)
	if caps != 1 || gat != 0 {
		t.Fatal("capturas", caps, "gatilho de fora", gat)
	}
	if _, err := b.DB.Exec("DELETE FROM capturas"); err == nil {
		t.Fatal("as capturas deixaram de ser permanentes")
	}
	for _, x := range []string{"", "não é um banco", string(arq[:len(arq)/2])} {
		if _, err := b.Receber(strings.NewReader(x)); err == nil {
			t.Fatalf("aceitou um arquivo inválido de %d bytes", len(x))
		}
	}
	if s, _ := filepath.Glob(filepath.Join(pb, "recebido-*")); len(s) != 0 {
		t.Fatal("sobrou pasta temporária", s)
	}
}
