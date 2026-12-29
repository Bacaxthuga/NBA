package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"quadranba/internal/atualiza"
	"quadranba/internal/loja"
	"quadranba/internal/tarefas"
)

var colecoes = map[string]bool{"listas": true, "notas": true, "filtros": true, "modelos": true, "cadernos": true, "marcacoes": true, "prospectos": true, "propostas": true, "graficos": true, "ligas": true}
var idRE = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,80}$`)

func (a *App) rotasUsuario() {
	a.rotasAtualizacao()
	a.j("GET /api/doc/{col}", func(r *http.Request) (any, error) {
		if !colecoes[r.PathValue("col")] {
			return nil, nada("Coleção desconhecida.")
		}
		return a.Loja.Docs(r.PathValue("col"))
	})
	a.j("PUT /api/doc/{col}/{id}", func(r *http.Request) (any, error) {
		if !colecoes[r.PathValue("col")] || !idRE.MatchString(r.PathValue("id")) {
			return nil, ruim("Identificador inválido.")
		}
		var v json.RawMessage
		if err := corpo(r, &v); err != nil {
			return nil, err
		}
		return map[string]bool{"ok": true}, a.Loja.SalvarDoc(r.PathValue("col"), r.PathValue("id"), v)
	})
	a.j("DELETE /api/doc/{col}/{id}", func(r *http.Request) (any, error) {
		if !colecoes[r.PathValue("col")] {
			return nil, nada("Coleção desconhecida.")
		}
		return map[string]bool{"ok": true}, a.Loja.ApagarDoc(r.PathValue("col"), r.PathValue("id"))
	})
	a.j("PUT /api/pref/{chave}", func(r *http.Request) (any, error) {
		k := r.PathValue("chave")
		if !idRE.MatchString(k) {
			return nil, ruim("Preferência inválida.")
		}
		var v json.RawMessage
		if err := corpo(r, &v); err != nil {
			return nil, err
		}
		if err := a.Loja.DefinirPref(k, v); err != nil {
			return nil, err
		}
		if k == "tema" && a.Tema != nil {
			a.Tema(string(v) == `"escuro"`)
		}
		if k == "integracao" {
			return a.integ.aplicar(), nil
		}
		return map[string]bool{"ok": true}, nil
	})
	a.j("GET /api/tarefas", a.tarefas)
	a.j("POST /api/tarefas/{id}/{acao}", func(r *http.Request) (any, error) {
		id := r.PathValue("id")
		switch r.PathValue("acao") {
		case "rodar":
			if !a.Agenda.Iniciar(a.ctx, id) {
				return nil, ruim("Esta tarefa já está em execução, aqui ou no serviço em segundo plano.")
			}
		case "cancelar":
			a.Agenda.Cancelar(id)
		case "pausar", "ativar":
			a.Loja.DB.Exec("UPDATE tarefas SET ativa=?, proxima='' WHERE id=?", r.PathValue("acao") == "ativar", id)
		case "horario":
			var x struct {
				Minutos int    `json:"minutos"`
				Hora    string `json:"hora"`
			}
			if err := corpo(r, &x); err != nil {
				return nil, err
			}
			if x.Hora != "" {
				if _, err := time.Parse("15:04", x.Hora); err != nil {
					return nil, ruim("Use o horário no formato 08:30.")
				}
			} else if x.Minutos < 1 || x.Minutos > 10080 {
				return nil, ruim("O intervalo vai de 1 minuto a 7 dias.")
			}
			a.Loja.DB.Exec("UPDATE tarefas SET minutos=?,hora=?,proxima='' WHERE id=?", x.Minutos, x.Hora, id)
		default:
			return nil, nada("Ação desconhecida.")
		}
		return map[string]bool{"ok": true}, nil
	})
	a.j("POST /api/rotinas", func(r *http.Request) (any, error) {
		var x struct {
			Ligadas bool `json:"ligadas"`
		}
		if err := corpo(r, &x); err != nil {
			return nil, err
		}
		if !x.Ligadas {
			for _, d := range tarefas.Defs {
				a.Agenda.Cancelar(d.ID)
			}
		}
		return map[string]bool{"ok": true}, a.Loja.DefinirPref("rotinas.ligadas", x.Ligadas)
	})
	a.j("POST /api/servico", func(r *http.Request) (any, error) {
		var x struct {
			Ligado bool `json:"ligado"`
		}
		if err := corpo(r, &x); err != nil {
			return nil, err
		}
		if a.Servico == nil {
			return nil, ruim("O serviço em segundo plano só existe no Windows.")
		}
		return map[string]bool{"ok": true}, a.Servico.Definir(x.Ligado)
	})
	a.j("POST /api/alertas/lidos", func(r *http.Request) (any, error) {
		_, err := a.Loja.DB.Exec("UPDATE alertas SET lido=1")
		return map[string]bool{"ok": true}, err
	})
	a.j("GET /api/backups", func(r *http.Request) (any, error) { return a.Loja.Backups(), nil })
	a.j("POST /api/backups", func(r *http.Request) (any, error) {
		n, err := a.Loja.Backup("manual")
		return map[string]string{"nome": n}, err
	})
	a.j("GET /api/pessoal", func(r *http.Request) (any, error) { // cópia para levar a outro aparelho
		n, err := a.Loja.Backup("transporte")
		if err != nil {
			return nil, err
		}
		b, err := os.ReadFile(filepath.Join(a.Loja.Pasta, "Backups", n))
		return arquivo{tipo: "application/octet-stream", nome: "Quadra-NBA-pessoal-" + time.Now().Format("2006-01-02") + ".quadra", dados: b}, err
	})
	a.j("POST /api/pessoal", func(r *http.Request) (any, error) {
		n, err := a.Loja.Receber(r.Body)
		if err == nil {
			err = a.Loja.PrepararRestauracao(n)
		}
		if err != nil {
			return nil, ruim("%s", err.Error())
		}
		return map[string]string{"mensagem": "O arquivo foi conferido. Seus favoritos, notas e listas aparecem quando o Quadra NBA for reaberto."}, nil
	})
	a.j("POST /api/backups/{nome}/restaurar", func(r *http.Request) (any, error) {
		if err := a.Loja.PrepararRestauracao(r.PathValue("nome")); err != nil {
			return nil, ruim("%s", err.Error())
		}
		return map[string]string{"mensagem": "O backup foi conferido. A restauração termina quando o Quadra NBA for reaberto."}, nil
	})
	a.j("POST /api/temporadas/{ano}/baixar", func(r *http.Request) (any, error) {
		ano, _ := strconv.Atoi(r.PathValue("ano"))
		if ano < 1996 || ano > tarefas.TemporadaAtual(time.Now()) {
			return nil, ruim("Temporada fora do intervalo.")
		}
		if !a.Loja.Reservar("base", a.Agenda.Dono, 20*time.Minute) {
			return nil, ruim("Outra coleta está em andamento.")
		}
		defer a.Loja.Liberar("base", a.Agenda.Dono)
		n, msg, err := a.Agenda.BaixarTemporada(r.Context(), ano)
		if err != nil {
			return nil, ruim("A temporada não foi baixada: %s", err)
		}
		return map[string]any{"registros": n, "mensagem": msg}, nil
	})
	a.j("GET /api/aovivo", func(r *http.Request) (any, error) {
		d, err := a.Agenda.Vivo.Placar(r.Context())
		if err != nil {
			fmt.Fprintln(os.Stderr, time.Now().Format("02/01/2006 15:04:05"), "ao vivo:", err)
			return map[string]any{"dia": a.Agenda.Dia(), "erro": "Não foi possível ler o placar: " + err.Error() + "."}, nil
		}
		a.Agenda.GuardarDia(d)
		return map[string]any{"dia": d}, nil
	})
	a.j("GET /api/aovivo/ultimo", func(r *http.Request) (any, error) {
		return map[string]any{"dia": a.Agenda.Dia(), "placares": a.Agenda.Placares()}, nil
	})
	a.j("GET /api/aovivo/{id}", func(r *http.Request) (any, error) {
		if id := r.PathValue("id"); len(id) != 10 && !strings.HasPrefix(id, "espn-") {
			return nil, ruim("Jogo inválido.")
		}
		a.Agenda.Placares() // jogos de dias anteriores continuam abrindo depois de reiniciar
		d, err := a.Agenda.Vivo.Jogo(r.Context(), r.PathValue("id"))
		if err != nil {
			return nil, erroHTTP{502, err.Error()}
		}
		return d, nil
	})
	a.j("POST /api/janela/{acao}", func(r *http.Request) (any, error) {
		switch r.PathValue("acao") {
		case "fechar":
			if a.Fechar != nil {
				go a.Fechar()
			}
		case "reiniciar":
			if a.Reiniciar == nil {
				return nil, ruim("Feche e abra o Quadra NBA.")
			}
			go a.Reiniciar()
		case "cheia", "normal":
			if a.Tela != nil {
				a.Tela(r.PathValue("acao") == "cheia")
			}
		}
		return map[string]bool{"ok": true}, nil
	})
}

func (a *App) tarefas(r *http.Request) (any, error) {
	out := []map[string]any{}
	for _, d := range tarefas.Defs {
		var at bool
		var m int
		var h, p string
		a.Loja.DB.QueryRow("SELECT ativa,minutos,hora,proxima FROM tarefas WHERE id=?", d.ID).Scan(&at, &m, &h, &p)
		x := map[string]any{"id": d.ID, "nome": d.Nome, "resumo": d.Resumo, "ativa": at, "minutos": m, "hora": h, "proxima": p, "ultimoSucesso": ""}
		var s string
		if a.Loja.DB.QueryRow("SELECT fim FROM execucoes WHERE tarefa=? AND estado='concluída' ORDER BY id DESC LIMIT 1", d.ID).Scan(&s) == nil {
			x["ultimoSucesso"] = s
		}
		out = append(out, x)
	}
	hist := []map[string]any{}
	q, err := a.Loja.DB.Query("SELECT id,tarefa,inicio,fim,estado,registros,mensagem,dono FROM execucoes ORDER BY id DESC LIMIT 80")
	if err != nil {
		return nil, err
	}
	defer q.Close()
	for q.Next() {
		var id, n int
		var t, i, f, e, m, d string
		q.Scan(&id, &t, &i, &f, &e, &n, &m, &d)
		dur := 0.
		if x, e1 := time.Parse(time.RFC3339, i); e1 == nil {
			if y, e2 := time.Parse(time.RFC3339, f); e2 == nil {
				dur = y.Sub(x).Seconds()
			}
		}
		hist = append(hist, map[string]any{"id": id, "tarefa": t, "inicio": i, "fim": f, "estado": e, "registros": n, "mensagem": m, "dono": d, "duracao": dur})
	}
	var es any
	if a.Servico != nil {
		es = a.Servico.Estado()
	}
	return map[string]any{"estadoServico": es, "tarefas": out, "historico": hist, "ligadas": a.Agenda.Ligado(), "progresso": a.Agenda.Progresso(), "servico": a.Servico != nil && a.Servico.Ligado(), "temServico": a.Servico != nil}, nil
}

var _ = loja.Agora

func (a *App) rotasAtualizacao() {
	raiz := filepath.Dir(a.Acervo.Pasta)
	a.j("POST /api/atualizacao", func(r *http.Request) (any, error) {
		f, err := os.CreateTemp("", "quadra-*.zip")
		if err != nil {
			return nil, err
		}
		defer os.Remove(f.Name())
		_, err = io.Copy(f, r.Body)
		f.Close()
		if err != nil {
			return nil, ruim("O pacote é grande demais ou o envio falhou.")
		}
		if _, err := a.Loja.Backup("antes-da-atualizacao"); err != nil {
			return nil, ruim("A atualização não começou porque o backup falhou.")
		}
		m, err := atualiza.Aplicar(f.Name(), raiz, a.Versao)
		if err != nil {
			return nil, ruim("%s", err.Error())
		}
		return map[string]string{"versao": m.Versao, "mensagem": "Versão " + m.Versao + " instalada. Feche e abra o Quadra NBA."}, nil
	})
	a.j("POST /api/atualizacao/reverter", func(r *http.Request) (any, error) {
		v, err := atualiza.Reverter(raiz)
		if err != nil {
			return nil, ruim("%s", err.Error())
		}
		return map[string]string{"versao": v, "mensagem": "Versão " + v + " restaurada. Feche e abra o Quadra NBA."}, nil
	})
}
