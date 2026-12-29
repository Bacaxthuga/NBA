package api

import (
	"fmt"
	"time"

	"quadranba/internal/base"
	"quadranba/internal/motor"
	"quadranba/internal/relatorio"
	"quadranba/internal/tarefas"
)

// BoletimHTML monta o resumo diário gravado pela rotina.
func BoletimHTML(versao string) func(*motor.Temporada, string) ([]byte, error) {
	return func(t *motor.Temporada, d string) ([]byte, error) {
		b := t.BoletimDia(d, 0)
		sg := func(id int64) string {
			if e := t.Eq[id]; e != nil {
				return e.Sigla
			}
			return "—"
		}
		js, ds, ls := &relatorio.Tabela{Colunas: []string{"Visitante", "Pts", "Mandante", "Pts"}}, &relatorio.Tabela{Colunas: []string{"Atleta", "Time", "PTS", "REB", "AST", "Game Score"}}, &relatorio.Tabela{Colunas: []string{"Atleta", "Time", "Situação", "Motivo"}}
		for _, j := range b.Jogos {
			js.Linhas = append(js.Linhas, []any{sg(j.Fora), int(j.PF), sg(j.Casa), int(j.PC)})
		}
		for _, x := range b.Destaques {
			a := x["a"].(*base.Atuacao)
			ds.Linhas = append(ds.Linhas, []any{a.Nome, sg(a.Time), int(a.PTS), int(a.ORB + a.DRB), int(a.AST), x["gs"]})
		}
		for _, l := range b.Lesoes {
			ls.Linhas = append(ls.Linhas, []any{l.Nome, sg(l.Time), l.Status, l.Motivo})
		}
		r := relatorio.Doc{Titulo: "Boletim de " + motor.DataBR(d), Sub: base.NomeTemporada(t.Ano), Cor: "#0b5351",
			Meta:   relatorio.Meta{Fonte: base.FonteNome, Periodo: motor.DataBR(d), Filtros: "todos os times", Amostra: fmt.Sprintf("%d jogos", len(b.Jogos)), Gerado: time.Now().In(tarefas.Brasilia).Format("02/01/2006 15:04") + " (Brasília)", Versao: versao},
			Secoes: []relatorio.Secao{{Titulo: "Resultados", Tabela: js}, {Titulo: "Destaques", Tabela: ds}, {Titulo: "Boletim de lesões", Tabela: ls}}}
		return r.HTML(), nil
	}
}
