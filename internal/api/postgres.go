package api

import (
	"context"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"quadranba/internal/base"
	"quadranba/internal/motor"
)

// replicar copia uma temporada para o esquema quadra, substituindo-a numa só transação.
func replicar(ctx context.Context, url, pasta string, ano int) (int, error) {
	c, err := pgx.Connect(ctx, url)
	if err != nil {
		return 0, err
	}
	defer c.Close(ctx)
	tx, err := c.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS quadra"); err != nil {
		return 0, err
	}
	p := func(n string) string { return filepath.Join(pasta, strconv.Itoa(ano), n+".parquet") }
	n := 0
	for _, f := range []func() (int, error){
		func() (int, error) { return copiar[base.Jogo](ctx, tx, p("jogos"), "jogos", ano) },
		func() (int, error) { return copiar[base.Atuacao](ctx, tx, p("atuacoes"), "atuacoes", ano) },
		func() (int, error) { return copiar[base.Arremesso](ctx, tx, p("arremessos"), "arremessos", ano) },
		func() (int, error) { return copiar[base.Jogador](ctx, tx, p("jogadores"), "jogadores", ano) },
		func() (int, error) { return copiar[base.Equipe](ctx, tx, p("equipes"), "equipes", ano) },
		func() (int, error) { return copiar[motor.ResumoAno](ctx, tx, p("resumo"), "resumo", ano) },
	} {
		k, err := f()
		if err != nil {
			return 0, err
		}
		n += k
	}
	if _, err := tx.Exec(ctx, `CREATE OR REPLACE VIEW quadra.v_medias AS SELECT temporada, pid, nome, sigla, fase, j, pts/j AS pts, (orb+drb)/j AS reb, ast/j AS ast, CASE WHEN fga+0.44*fta>0 THEN 100*pts/(2*(fga+0.44*fta)) END AS ts FROM quadra.resumo WHERE j>0`); err != nil {
		return 0, err
	}
	return n, tx.Commit(ctx)
}

func copiar[T any](ctx context.Context, tx pgx.Tx, arq, nome string, ano int) (int, error) {
	v, err := base.Ler[T](arq)
	if err != nil {
		return 0, err
	}
	tp := reflect.TypeFor[T]()
	cs, df := []string{"temporada"}, []string{"temporada integer NOT NULL"}
	for i := 0; i < tp.NumField(); i++ {
		n, _, _ := strings.Cut(tp.Field(i).Tag.Get("parquet"), ",")
		k := map[reflect.Kind]string{reflect.String: "text", reflect.Int64: "bigint", reflect.Int32: "integer", reflect.Bool: "boolean", reflect.Float64: "double precision"}[tp.Field(i).Type.Kind()]
		cs, df = append(cs, n), append(df, pgx.Identifier{n}.Sanitize()+" "+k)
	}
	id := pgx.Identifier{"quadra", nome}
	if _, err := tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS "+id.Sanitize()+"("+strings.Join(df, ",")+")"); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, "DELETE FROM "+id.Sanitize()+" WHERE temporada=$1", ano); err != nil {
		return 0, err
	}
	n, err := tx.CopyFrom(ctx, id, cs, pgx.CopyFromSlice(len(v), func(i int) ([]any, error) {
		x := reflect.ValueOf(v[i])
		l := []any{ano}
		for k := 0; k < x.NumField(); k++ {
			l = append(l, x.Field(k).Interface())
		}
		return l, nil
	}))
	return int(n), err
}
