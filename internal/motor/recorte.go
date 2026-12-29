package motor

import (
	"fmt"
	"sort"
	"time"

	"quadranba/internal/base"
)

// Recorte define quais jogos entram em um cálculo. Corte é a última data
// visível: nada posterior a ela participa.
type Recorte struct {
	Fase    string `json:"fase"`    // RS, PO, PI, CUP ou TODAS
	Periodo string `json:"periodo"` // tudo, u5, u10, u15, u20, pre, pos, casa, fora, datas
	Base    string `json:"base"`    // "time" ou "jogador": a quem se referem os últimos N jogos
	De      string `json:"de"`
	Ate     string `json:"ate"`
	Corte   string `json:"corte"`
}

func (r Recorte) chave() string {
	return fmt.Sprint(r.Fase, "|", r.Periodo, "|", r.Base, "|", r.De, "|", r.Ate, "|", r.Corte)
}

func (r Recorte) Ultimos() int {
	switch r.Periodo {
	case "u5":
		return 5
	case "u10":
		return 10
	case "u15":
		return 15
	case "u20":
		return 20
	}
	return 0
}

func (r Recorte) Descrever(t *Temporada) string {
	f := map[string]string{"RS": "temporada regular", "PO": "playoffs", "PI": "play-in", "CUP": "final da Copa", "TODAS": "todas as fases"}[r.Fase]
	p := map[string]string{"": "período completo", "tudo": "período completo", "pre": "antes do All-Star", "pos": "depois do All-Star", "casa": "em casa", "fora": "fora de casa"}[r.Periodo]
	if n := r.Ultimos(); n > 0 {
		p = fmt.Sprintf("últimos %d jogos da equipe", n)
		if r.Base == "jogador" {
			p = fmt.Sprintf("últimas %d atuações do jogador", n)
		}
	}
	if r.Periodo == "datas" {
		p = "de " + DataBR(r.De) + " a " + DataBR(r.Ate)
	}
	return fmt.Sprintf("%s, %s, %s, dados até %s", base.NomeTemporada(t.Ano), f, p, DataBR(t.DadosAte(r)))
}

func DataBR(d string) string {
	if len(d) < 10 {
		return "—"
	}
	return d[8:10] + "/" + d[5:7] + "/" + d[:4]
}

func Dias(a, b string) int {
	x, e1 := time.Parse("2006-01-02", a)
	y, e2 := time.Parse("2006-01-02", b)
	if e1 != nil || e2 != nil {
		return 0
	}
	return int(y.Sub(x).Hours()/24 + .5)
}

func Somar(d string, n int) string {
	x, err := time.Parse("2006-01-02", d)
	if err != nil {
		return d
	}
	return x.AddDate(0, 0, n).Format("2006-01-02")
}

// Visivel informa se o jogo terminou e está dentro do corte e da fase.
func (r Recorte) Visivel(j *base.Jogo) bool {
	return j.Final && (r.Corte == "" || j.Data <= r.Corte) && (r.Fase == "TODAS" || j.Fase == r.Fase || r.Fase == "")
}

func (t *Temporada) DadosAte(r Recorte) string {
	u := ""
	for i := range t.Jogos {
		if r.Visivel(&t.Jogos[i]) && t.Jogos[i].Data > u {
			u = t.Jogos[i].Data
		}
	}
	return u
}

// selecao responde se um jogo entra no recorte do ponto de vista de um time.
type selecao struct {
	t   *Temporada
	r   Recorte
	ult map[int64]map[string]bool
}

func (t *Temporada) selecionar(r Recorte) *selecao {
	s := &selecao{t: t, r: r}
	if n := r.Ultimos(); n > 0 && r.Base != "jogador" {
		s.ult = map[int64]map[string]bool{}
		por := map[int64][]*base.Jogo{}
		for i := range t.Jogos {
			if j := &t.Jogos[i]; r.Visivel(j) {
				por[j.Casa] = append(por[j.Casa], j)
				por[j.Fora] = append(por[j.Fora], j)
			}
		}
		for tm, js := range por {
			sort.Slice(js, func(a, b int) bool { return js[a].Data+js[a].ID > js[b].Data+js[b].ID })
			s.ult[tm] = map[string]bool{}
			for _, j := range js[:min(n, len(js))] {
				s.ult[tm][j.ID] = true
			}
		}
	}
	return s
}

func (s *selecao) entra(j *base.Jogo, time int64) bool {
	if j == nil || !s.r.Visivel(j) {
		return false
	}
	switch s.r.Periodo {
	case "pre":
		return s.t.AllStar != "" && j.Data <= s.t.AllStar && j.Fase == base.Regular
	case "pos":
		return s.t.AllStar != "" && j.Data > s.t.AllStar && j.Fase == base.Regular
	case "casa":
		return j.Casa == time
	case "fora":
		return j.Fora == time
	case "datas":
		return (s.r.De == "" || j.Data >= s.r.De) && (s.r.Ate == "" || j.Data <= s.r.Ate)
	}
	if s.ult != nil {
		return s.ult[time][j.ID]
	}
	return true
}

// Atuacoes devolve as atuações com minutos de um jogador no recorte, em ordem.
func (t *Temporada) Atuacoes(pid int64, r Recorte) []*base.Atuacao {
	return t.atuacoes(t.selecionar(r), pid)
}

func (t *Temporada) atuacoes(s *selecao, pid int64) []*base.Atuacao {
	var v []*base.Atuacao
	for _, a := range t.AtuPID[pid] {
		if a.Jogou() && s.entra(t.JogoIdx[a.Jogo], a.Time) {
			v = append(v, a)
		}
	}
	if n := s.r.Ultimos(); n > 0 && s.r.Base == "jogador" && len(v) > n {
		v = v[len(v)-n:]
	}
	return v
}
