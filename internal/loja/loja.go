// Package loja guarda no SQLite tudo o que pertence ao usuário e ao histórico
// das rotinas. A base histórica fica fora daqui, em Parquet.
package loja

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type Loja struct {
	DB    *sql.DB
	Pasta string
}

// Cada migração roda uma vez, dentro de uma transação. Nunca altere uma já publicada.
var migracoes = []string{
	`CREATE TABLE preferencias(chave TEXT PRIMARY KEY, valor TEXT NOT NULL);
	 CREATE TABLE documentos(colecao TEXT NOT NULL, id TEXT NOT NULL, dados TEXT NOT NULL, criado TEXT NOT NULL, alterado TEXT NOT NULL, PRIMARY KEY(colecao,id));
	 CREATE TABLE capturas(id INTEGER PRIMARY KEY, jogo TEXT NOT NULL, janela TEXT NOT NULL, criada TEXT NOT NULL, inicio TEXT NOT NULL, antecedencia INTEGER NOT NULL,
	   modelo TEXT NOT NULL, corte TEXT NOT NULL, aovivo INTEGER NOT NULL DEFAULT 0, chance REAL NOT NULL, pc REAL NOT NULL, pf REAL NOT NULL, dados TEXT NOT NULL, UNIQUE(jogo,janela,aovivo));
	 CREATE TRIGGER capturas_imutaveis BEFORE UPDATE ON capturas BEGIN SELECT RAISE(ABORT,'capturas de previsão não podem ser alteradas'); END;
	 CREATE TRIGGER capturas_permanentes BEFORE DELETE ON capturas BEGIN SELECT RAISE(ABORT,'capturas de previsão não podem ser apagadas'); END;
	 CREATE TABLE resultados(jogo TEXT PRIMARY KEY, pc INTEGER NOT NULL, pf INTEGER NOT NULL, conferido TEXT NOT NULL);`,
	`CREATE TABLE tarefas(id TEXT PRIMARY KEY, ativa INTEGER NOT NULL, minutos INTEGER NOT NULL, hora TEXT NOT NULL DEFAULT '', proxima TEXT NOT NULL DEFAULT '');
	 CREATE TABLE execucoes(id INTEGER PRIMARY KEY, tarefa TEXT NOT NULL, inicio TEXT NOT NULL, fim TEXT NOT NULL DEFAULT '', estado TEXT NOT NULL, registros INTEGER NOT NULL DEFAULT 0, mensagem TEXT NOT NULL DEFAULT '', dono TEXT NOT NULL);
	 CREATE INDEX execucoes_tarefa ON execucoes(tarefa,id DESC);
	 CREATE TABLE reservas(tarefa TEXT PRIMARY KEY, dono TEXT NOT NULL, expira INTEGER NOT NULL);`,
	`CREATE TABLE alertas(id INTEGER PRIMARY KEY, chave TEXT UNIQUE NOT NULL, criado TEXT NOT NULL, texto TEXT NOT NULL, alvo TEXT NOT NULL DEFAULT '', lido INTEGER NOT NULL DEFAULT 0);`,
}

func Agora() string { return time.Now().UTC().Format(time.RFC3339) }

func dsn(c string) string {
	return "file:" + filepath.ToSlash(c) + "?_pragma=busy_timeout(8000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
}

// Abrir abre ou cria o banco e aplica as migrações pendentes. Uma instalação
// existente recebe antes um backup conferido.
func Abrir(pasta string) (*Loja, error) {
	if err := os.MkdirAll(filepath.Join(pasta, "Backups"), 0o755); err != nil {
		return nil, err
	}
	c := filepath.Join(pasta, "quadra.db")
	if p := c + ".restaurar"; existe(p) { // restauração pedida na sessão anterior
		if err := Verificar(p); err != nil {
			os.Rename(p, p+".invalido")
		} else {
			for _, s := range []string{"-wal", "-shm"} {
				os.Remove(c + s)
			}
			os.Rename(c, c+".antes-da-restauracao")
			if err := os.Rename(p, c); err != nil {
				return nil, err
			}
		}
	}
	db, err := sql.Open("sqlite", dsn(c))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(4)
	l := &Loja{DB: db, Pasta: pasta}
	if err := l.migrar(); err != nil {
		db.Close()
		return nil, err
	}
	return l, nil
}

func existe(p string) bool { _, err := os.Stat(p); return err == nil }

func (l *Loja) Versao() (v int) {
	l.DB.QueryRow("PRAGMA user_version").Scan(&v)
	return
}

func (l *Loja) migrar() error {
	v := l.Versao()
	if v > len(migracoes) {
		return fmt.Errorf("este banco foi criado por uma versão mais nova do Quadra NBA (formato %d)", v)
	}
	if v > 0 && v < len(migracoes) {
		if _, err := l.Backup("antes-da-migracao"); err != nil {
			return fmt.Errorf("a migração não começou porque o backup falhou: %w", err)
		}
	}
	for ; v < len(migracoes); v++ {
		tx, err := l.DB.Begin()
		if err != nil {
			return err
		}
		var atual int // outra instância pode ter migrado
		tx.QueryRow("PRAGMA user_version").Scan(&atual)
		if atual > v {
			tx.Rollback()
			continue
		}
		if _, err = tx.Exec(migracoes[v]); err == nil {
			_, err = tx.Exec(fmt.Sprintf("PRAGMA user_version=%d", v+1))
		}
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("migração %d: %w", v+1, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}

func Verificar(c string) error {
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(c)+"?mode=ro")
	if err != nil {
		return err
	}
	defer db.Close()
	var r string
	if err := db.QueryRow("PRAGMA integrity_check").Scan(&r); err != nil {
		return err
	}
	if r != "ok" {
		return errors.New("backup corrompido: " + r)
	}
	var n int
	return db.QueryRow("SELECT count(*) FROM preferencias").Scan(&n)
}

type ArquivoBackup struct {
	Nome  string `json:"nome"`
	Bytes int64  `json:"bytes"`
	Em    string `json:"em"`
}

func (l *Loja) Backup(motivo string) (string, error) {
	nome := time.Now().UTC().Format("20060102-150405.000") + "-" + motivo + ".db"
	c := filepath.Join(l.Pasta, "Backups", nome)
	if _, err := l.DB.Exec("VACUUM INTO ?", c); err != nil {
		return "", err
	}
	if err := Verificar(c); err != nil {
		os.Remove(c)
		return "", err
	}
	bs := l.Backups()
	for _, b := range bs[min(20, len(bs)):] {
		os.Remove(filepath.Join(l.Pasta, "Backups", b.Nome))
	}
	return nome, nil
}

func (l *Loja) Backups() []ArquivoBackup {
	es, _ := os.ReadDir(filepath.Join(l.Pasta, "Backups"))
	out := []ArquivoBackup{}
	for _, e := range es {
		if i, err := e.Info(); err == nil && strings.HasSuffix(e.Name(), ".db") {
			out = append(out, ArquivoBackup{e.Name(), i.Size(), i.ModTime().UTC().Format(time.RFC3339)})
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Nome > out[b].Nome })
	return out
}

// PrepararRestauracao confere o backup e o deixa pronto para a próxima abertura.
func (l *Loja) PrepararRestauracao(nome string) error {
	if nome != filepath.Base(nome) || !strings.HasSuffix(nome, ".db") {
		return errors.New("nome de backup inválido")
	}
	c := filepath.Join(l.Pasta, "Backups", nome)
	if err := Verificar(c); err != nil {
		return err
	}
	if _, err := l.Backup("antes-da-restauracao"); err != nil {
		return err
	}
	b, err := os.ReadFile(c)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(l.Pasta, "quadra.db.restaurar"), b, 0o600)
}

func (l *Loja) Pref(chave string, alvo any) bool {
	var s string
	if l.DB.QueryRow("SELECT valor FROM preferencias WHERE chave=?", chave).Scan(&s) != nil {
		return false
	}
	return json.Unmarshal([]byte(s), alvo) == nil
}

func (l *Loja) DefinirPref(chave string, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = l.DB.Exec("INSERT INTO preferencias VALUES(?,?) ON CONFLICT(chave) DO UPDATE SET valor=excluded.valor", chave, string(b))
	return err
}

func (l *Loja) Prefs() map[string]json.RawMessage {
	out := map[string]json.RawMessage{}
	r, err := l.DB.Query("SELECT chave,valor FROM preferencias")
	if err != nil {
		return out
	}
	defer r.Close()
	for r.Next() {
		var k, v string
		r.Scan(&k, &v)
		out[k] = json.RawMessage(v)
	}
	return out
}

type Doc struct {
	ID       string          `json:"id"`
	Dados    json.RawMessage `json:"dados"`
	Criado   string          `json:"criado"`
	Alterado string          `json:"alterado"`
}

func (l *Loja) Docs(col string) ([]Doc, error) {
	r, err := l.DB.Query("SELECT id,dados,criado,alterado FROM documentos WHERE colecao=? ORDER BY alterado DESC", col)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	out := []Doc{}
	for r.Next() {
		var d Doc
		var s string
		if err := r.Scan(&d.ID, &s, &d.Criado, &d.Alterado); err != nil {
			return nil, err
		}
		d.Dados = json.RawMessage(s)
		out = append(out, d)
	}
	return out, r.Err()
}

func (l *Loja) Doc(col, id string) (*Doc, error) {
	d := &Doc{ID: id}
	var s string
	err := l.DB.QueryRow("SELECT dados,criado,alterado FROM documentos WHERE colecao=? AND id=?", col, id).Scan(&s, &d.Criado, &d.Alterado)
	d.Dados = json.RawMessage(s)
	return d, err
}

func (l *Loja) SalvarDoc(col, id string, dados json.RawMessage) error {
	if !json.Valid(dados) {
		return errors.New("conteúdo inválido")
	}
	a := Agora()
	_, err := l.DB.Exec(`INSERT INTO documentos VALUES(?,?,?,?,?) ON CONFLICT(colecao,id) DO UPDATE SET dados=excluded.dados, alterado=excluded.alterado`, col, id, string(dados), a, a)
	return err
}

func (l *Loja) ApagarDoc(col, id string) error {
	_, err := l.DB.Exec("DELETE FROM documentos WHERE colecao=? AND id=?", col, id)
	return err
}

// Reservar toma a tarefa para este processo se estiver livre ou vencida.
func (l *Loja) Reservar(tarefa, dono string, prazo time.Duration) bool {
	a := time.Now().UnixMilli()
	r, err := l.DB.Exec(`INSERT INTO reservas VALUES(?,?,?) ON CONFLICT(tarefa) DO UPDATE SET dono=excluded.dono, expira=excluded.expira WHERE reservas.expira<? OR reservas.dono=excluded.dono`,
		tarefa, dono, a+prazo.Milliseconds(), a)
	if err != nil {
		return false
	}
	n, _ := r.RowsAffected()
	return n == 1
}

func (l *Loja) Liberar(tarefa, dono string) {
	l.DB.Exec("DELETE FROM reservas WHERE tarefa=? AND dono=?", tarefa, dono)
}

func (l *Loja) Alertar(chave, texto, alvo string) bool {
	r, err := l.DB.Exec("INSERT OR IGNORE INTO alertas(chave,criado,texto,alvo) VALUES(?,?,?,?)", chave, Agora(), texto, alvo)
	if err != nil {
		return false
	}
	n, _ := r.RowsAffected()
	return n == 1
}
