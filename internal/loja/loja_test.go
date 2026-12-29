package loja

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func abrir(t *testing.T, p string) *Loja {
	t.Helper()
	l, err := Abrir(p)
	if err != nil {
		t.Fatal(err)
	}
	return l
}

func TestMigracaoComBackup(t *testing.T) {
	p := t.TempDir()
	todas := migracoes
	defer func() { migracoes = todas }()
	migracoes = todas[:1]
	l := abrir(t, p)
	l.DefinirPref("tema", "escuro")
	l.DB.Close()
	migracoes = todas
	l = abrir(t, p)
	if l.Versao() != len(todas) || len(l.Backups()) != 1 {
		t.Fatalf("versão %d, backups %d", l.Versao(), len(l.Backups()))
	}
	var s string
	if !l.Pref("tema", &s) || s != "escuro" {
		t.Error("preferência perdida na migração")
	}
	l.DB.Close()
	l = abrir(t, p) // repetir não muda nada
	if l.Versao() != len(todas) || len(l.Backups()) != 1 {
		t.Error("a segunda abertura migrou de novo")
	}
	l.DB.Close()
	// Uma migração com erro não deixa mudança parcial.
	migracoes = append(append([]string{}, todas...), "CREATE TABLE meia(x); INSERT INTO inexistente VALUES(1);")
	if _, err := Abrir(p); err == nil {
		t.Fatal("a migração quebrada deveria falhar")
	}
	migracoes = todas
	l = abrir(t, p)
	defer l.DB.Close()
	var n int
	l.DB.QueryRow("SELECT count(*) FROM sqlite_master WHERE name='meia'").Scan(&n)
	if n != 0 || l.Versao() != len(todas) {
		t.Error("a migração com falha deixou resíduos")
	}
}

func TestCapturasImutaveis(t *testing.T) {
	l := abrir(t, t.TempDir())
	defer l.DB.Close()
	in := "INSERT OR IGNORE INTO capturas(jogo,janela,criada,inicio,antecedencia,modelo,corte,chance,pc,pf,dados) VALUES('1','24h','a','b',10,'m','c',?,1,1,'{}')"
	l.DB.Exec(in, 60)
	l.DB.Exec(in, 90) // a mesma janela não é regravada
	if _, err := l.DB.Exec("UPDATE capturas SET chance=99"); err == nil {
		t.Error("captura alterada")
	}
	if _, err := l.DB.Exec("DELETE FROM capturas"); err == nil {
		t.Error("captura apagada")
	}
	var c float64
	l.DB.QueryRow("SELECT chance FROM capturas").Scan(&c)
	if c != 60 {
		t.Errorf("chance %v", c)
	}
}

func TestBackupERestauracao(t *testing.T) {
	p := t.TempDir()
	l := abrir(t, p)
	l.SalvarDoc("notas", "a", json.RawMessage(`{"texto":"antes"}`))
	b, err := l.Backup("manual")
	if err != nil {
		t.Fatal(err)
	}
	l.SalvarDoc("notas", "a", json.RawMessage(`{"texto":"depois"}`))
	for _, ruim := range []string{"../fora.db", "nada.db", "x.txt"} {
		if l.PrepararRestauracao(ruim) == nil {
			t.Error("aceitou " + ruim)
		}
	}
	os.WriteFile(filepath.Join(p, "Backups", "lixo.db"), []byte("não é um banco"), 0o600)
	if l.PrepararRestauracao("lixo.db") == nil {
		t.Error("aceitou backup corrompido")
	}
	if err := l.PrepararRestauracao(b); err != nil {
		t.Fatal(err)
	}
	l.DB.Close()
	l = abrir(t, p)
	defer l.DB.Close()
	d, err := l.Doc("notas", "a")
	if err != nil || string(d.Dados) != `{"texto":"antes"}` {
		t.Errorf("restauração: %v %v", d, err)
	}
	achou := false
	for _, x := range l.Backups() {
		achou = achou || filepath.Ext(x.Nome) == ".db" && len(x.Nome) > 20 && x.Nome[len(x.Nome)-23:] == "antes-da-restauracao.db"
	}
	if !achou {
		t.Error("faltou o backup anterior à restauração")
	}
}

func TestReservaEntreInstancias(t *testing.T) {
	p := t.TempDir()
	a, b := abrir(t, p), abrir(t, p)
	defer a.DB.Close()
	defer b.DB.Close()
	if !a.Reservar("base", "janela", 200*time.Millisecond) || b.Reservar("base", "servico", time.Second) {
		t.Fatal("duas instâncias com a mesma tarefa")
	}
	if !a.Reservar("base", "janela", 200*time.Millisecond) {
		t.Error("o dono não renovou")
	}
	time.Sleep(260 * time.Millisecond)
	if !b.Reservar("base", "servico", time.Second) {
		t.Error("a reserva vencida não foi retomada")
	}
	a.Liberar("base", "janela") // só o dono atual libera
	if a.Reservar("base", "janela", time.Second) {
		t.Error("quem perdeu a reserva a liberou")
	}
}
