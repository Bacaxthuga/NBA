package api

import (
	"encoding/json"
	"math"
	"net/http"
	"sync"
	"time"

	"quadranba/internal/franquia"
	"quadranba/internal/motor"
)

var frMu sync.Mutex

func (a *App) rotasFranquia() {
	ler := func(id string) (*franquia.Universo, error) {
		d, err := a.Loja.Doc("franquias", id)
		if err != nil {
			return nil, nada("Franquia não encontrada.")
		}
		u := &franquia.Universo{}
		return u, json.Unmarshal(d.Dados, u)
	}
	gravar := func(u *franquia.Universo) error {
		b, err := json.Marshal(u)
		if err != nil {
			return err
		}
		return a.Loja.SalvarDoc("franquias", u.ID, b)
	}
	a.j("GET /api/franquias", func(r *http.Request) (any, error) {
		ds, err := a.Loja.Docs("franquias")
		out := []map[string]any{}
		for _, d := range ds {
			u := &franquia.Universo{}
			if json.Unmarshal(d.Dados, u) == nil {
				out = append(out, map[string]any{"id": u.ID, "nome": u.Nome, "ano": u.Ano, "fase": u.Fase, "meu": u.Meu, "alterado": d.Alterado})
			}
		}
		return out, err
	})
	a.t("POST /api/franquias", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		var p struct {
			Nome string `json:"nome"`
			Time int64  `json:"time"`
		}
		if err := corpo(r, &p); err != nil {
			return nil, err
		}
		if p.Nome == "" {
			return nil, ruim("Dê um nome à franquia.")
		}
		var ts []*franquia.Time
		for _, l := range t.Classificacao("") {
			ts = append(ts, &franquia.Time{ID: l.Time, Sigla: l.Sigla, Nome: l.Nome})
		}
		var as []*franquia.Atleta
		for _, l := range t.Tabela(motor.Recorte{Fase: "RS", Periodo: "tudo", Base: "time"}, "jogo") {
			gs, _ := l.V["gs"].(float64)
			mn, _ := l.V["min"].(float64)
			net, _ := l.V["net"].(float64)
			j, _ := l.V["j"].(float64)
			f := j / (j + 8) // poucos jogos puxam a nota para baixo
			o := 55 + f*(math.Sqrt(math.Max(0, gs))*7.2+mn*.17+math.Max(-3, math.Min(3, net*.15)))
			id := l.Idade
			if id == 0 {
				id = 26
			}
			pos := l.Pos
			if pos == "" {
				pos = "F"
			}
			o = math.Round(math.Min(98, o)*10) / 10
			as = append(as, &franquia.Atleta{ID: l.PID, Nome: l.Nome, Pos: pos, Idade: id, OVR: o, Pot: math.Min(99, o+math.Max(0, float64(26-id))*1.3), Time: l.Time})
		}
		u, err := franquia.Novo(aleatorio()[:12], p.Nome, t.Ano, p.Time, ts, as, uint64(time.Now().UnixNano()))
		if err != nil {
			return nil, ruim("%s", err.Error())
		}
		return u, gravar(u)
	})
	a.j("GET /api/franquias/{id}", func(r *http.Request) (any, error) { return ler(r.PathValue("id")) })
	a.j("DELETE /api/franquias/{id}", func(r *http.Request) (any, error) {
		return map[string]bool{"ok": true}, a.Loja.ApagarDoc("franquias", r.PathValue("id"))
	})
	a.j("POST /api/franquias/{id}/{acao}", func(r *http.Request) (any, error) {
		frMu.Lock()
		defer frMu.Unlock()
		u, err := ler(r.PathValue("id"))
		if err != nil {
			return nil, err
		}
		var p struct {
			Rodadas int     `json:"rodadas"`
			Atleta  int64   `json:"atleta"`
			Outro   int64   `json:"outro"`
			Dou     []int64 `json:"dou"`
			Recebo  []int64 `json:"recebo"`
		}
		if err := corpo(r, &p); err != nil {
			return nil, err
		}
		switch r.PathValue("acao") {
		case "avancar":
			err = u.Avancar(max(1, min(p.Rodadas, 200)))
		case "trocar":
			err = u.Trocar(p.Outro, p.Dou, p.Recebo)
		case "contratar":
			err = u.Contratar(p.Atleta)
		case "dispensar":
			err = u.Dispensar(p.Atleta)
		case "draftar":
			err = u.Draftar(p.Atleta)
		default:
			err = ruim("Ação desconhecida.")
		}
		if err != nil {
			return nil, ruim("%s", err.Error())
		}
		return u, gravar(u)
	})
}
