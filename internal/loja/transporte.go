package loja

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Tabelas que acompanham a pessoa de um aparelho para outro. Reservas são
// travas de execução e ficam de fora.
var pessoais = []string{"preferencias", "documentos", "capturas", "resultados", "tarefas", "execucoes", "alertas"}

// Receber importa o banco pessoal feito em outro aparelho e o deixa em Backups,
// pronto para restaurar. Só as linhas são lidas: o arquivo recebido nunca vira o
// banco do programa, então nada que venha junto nele (gatilhos, visões) é usado.
func (l *Loja) Receber(r io.Reader) (string, error) {
	t, err := os.MkdirTemp(l.Pasta, "recebido-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(t)
	c := filepath.Join(t, "origem.db")
	f, err := os.OpenFile(c, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	_, err = io.Copy(f, r)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return "", err
	}
	o, err := sql.Open("sqlite", "file:"+filepath.ToSlash(c)+"?mode=ro&_pragma=trusted_schema(0)")
	if err != nil {
		return "", err
	}
	defer o.Close()
	o.SetMaxOpenConns(1)
	var v, n int
	var ok string
	if o.QueryRow("PRAGMA integrity_check(1)").Scan(&ok) != nil || ok != "ok" {
		return "", errors.New("este arquivo não é um banco pessoal do Quadra NBA ou está danificado")
	}
	o.QueryRow("PRAGMA user_version").Scan(&v)
	o.QueryRow("SELECT count(*) FROM sqlite_schema WHERE type='table' AND name IN ('preferencias','documentos')").Scan(&n)
	if v < 1 || n != 2 {
		return "", errors.New("este arquivo não é um banco pessoal do Quadra NBA")
	}
	if v > len(migracoes) {
		return "", errors.New("este arquivo foi feito por uma versão mais nova do Quadra NBA. Atualize este aparelho primeiro")
	}
	d, err := Abrir(filepath.Join(t, "novo"))
	if err != nil {
		return "", err
	}
	for _, x := range pessoais {
		if err = copiar(o, d.DB, x); err != nil {
			break
		}
	}
	nome := time.Now().UTC().Format("20060102-150405.000") + "-outro-aparelho.db"
	if err == nil {
		_, err = d.DB.Exec("VACUUM INTO ?", filepath.Join(l.Pasta, "Backups", nome))
	}
	d.DB.Close()
	if err != nil {
		return "", fmt.Errorf("a cópia dos dados falhou: %w", err)
	}
	return nome, nil
}

func colunas(db *sql.DB, tabela string) ([]string, error) {
	r, err := db.Query("SELECT name FROM pragma_table_info(?)", tabela)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	var cs []string
	for r.Next() {
		var c string
		if err := r.Scan(&c); err != nil {
			return nil, err
		}
		cs = append(cs, c)
	}
	return cs, r.Err()
}

func copiar(o, d *sql.DB, tabela string) error {
	var n int
	o.QueryRow("SELECT count(*) FROM sqlite_schema WHERE type='table' AND name=?", tabela).Scan(&n)
	if n == 0 { // banco de uma versão anterior
		return nil
	}
	tem, err := colunas(o, tabela)
	if err != nil {
		return err
	}
	nossas, err := colunas(d, tabela)
	if err != nil {
		return err
	}
	var cs []string
	for _, c := range nossas {
		for _, x := range tem {
			if c == x {
				cs = append(cs, c)
			}
		}
	}
	lista := strings.Join(cs, ",") // nomes do nosso próprio esquema
	rs, err := o.Query("SELECT " + lista + " FROM " + tabela)
	if err != nil {
		return err
	}
	defer rs.Close()
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	p, err := tx.Prepare("INSERT OR REPLACE INTO " + tabela + "(" + lista + ") VALUES(?" + strings.Repeat(",?", len(cs)-1) + ")")
	if err != nil {
		return err
	}
	v, ap := make([]any, len(cs)), make([]any, len(cs))
	for i := range v {
		ap[i] = &v[i]
	}
	for rs.Next() {
		if err := rs.Scan(ap...); err != nil {
			return err
		}
		if _, err := p.Exec(v...); err != nil {
			return err
		}
	}
	if err := rs.Err(); err != nil {
		return err
	}
	return tx.Commit()
}
