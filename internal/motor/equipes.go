package motor

import (
	"fmt"
	"math"
	"sort"

	"quadranba/internal/base"
)

type LinhaClass struct {
	Time   int64   `json:"time"`
	Sigla  string  `json:"sigla"`
	Nome   string  `json:"nome"`
	Conf   string  `json:"conf"`
	Div    string  `json:"div"`
	V      int     `json:"v"`
	D      int     `json:"d"`
	Pct    float64 `json:"pct"`
	GB     float64 `json:"gb"`
	Casa   string  `json:"casa"`
	Fora   string  `json:"fora"`
	CV     int     `json:"confV"`
	CD     int     `json:"confD"`
	U10    string  `json:"u10"`
	Seq    string  `json:"seq"`
	Saldo  any     `json:"saldo"`
	PosC   int     `json:"posConf"`
	PosD   int     `json:"posDiv"`
	saldoT float64
	hh     map[int64][2]int
}

// Classificacao reconstrói a tabela da temporada regular até a data. Empates:
// aproveitamento, confronto direto (dois times), aproveitamento na conferência
// e saldo. Grupos de três ou mais usam conferência e saldo (simplificação).
func (t *Temporada) Classificacao(corte string) []*LinhaClass {
	m := map[int64]*LinhaClass{}
	for id, e := range t.Eq {
		m[id] = &LinhaClass{Time: id, Sigla: e.Sigla, Nome: e.Nome, Conf: e.Conf, Div: e.Div, hh: map[int64][2]int{}}
	}
	type par struct{ v, d int }
	casa, fora := map[int64]*par{}, map[int64]*par{}
	res := map[int64][]bool{}
	for id := range m {
		casa[id], fora[id] = &par{}, &par{}
	}
	r := Recorte{Fase: base.Regular, Corte: corte}
	for i := range t.Jogos {
		j := &t.Jogos[i]
		if !r.Visivel(j) || m[j.Casa] == nil || m[j.Fora] == nil {
			continue
		}
		for _, tm := range []int64{j.Casa, j.Fora} {
			l, adv := m[tm], Adversario(j, tm)
			v := t.venceu(j, tm)
			p := casa[tm]
			sl := float64(j.PC - j.PF)
			if tm == j.Fora {
				p, sl = fora[tm], -sl
			}
			l.saldoT += sl
			h := l.hh[adv]
			if v {
				l.V++
				p.v++
				h[0]++
			} else {
				l.D++
				p.d++
				h[1]++
			}
			l.hh[adv] = h
			if m[adv].Conf == l.Conf {
				if v {
					l.CV++
				} else {
					l.CD++
				}
			}
			res[tm] = append(res[tm], v)
		}
	}
	var ls []*LinhaClass
	for id, l := range m {
		l.Pct = float64(l.V) / math.Max(1, float64(l.V+l.D))
		l.Casa, l.Fora = fmt.Sprintf("%d-%d", casa[id].v, casa[id].d), fmt.Sprintf("%d-%d", fora[id].v, fora[id].d)
		l.Saldo = Num(Div(l.saldoT, float64(l.V+l.D)))
		rs := res[id]
		v := 0
		ini := max(0, len(rs)-10)
		for _, x := range rs[ini:] {
			if x {
				v++
			}
		}
		l.U10 = fmt.Sprintf("%d-%d", v, len(rs)-ini-v)
		if n := len(rs); n > 0 {
			k := 1
			for k < n && rs[n-1-k] == rs[n-1] {
				k++
			}
			l.Seq = map[bool]string{true: "V", false: "D"}[rs[n-1]] + fmt.Sprint(k)
		}
		ls = append(ls, l)
	}
	Ordenar(ls)
	pc, pd := map[string]int{}, map[string]int{}
	lider := map[string]*LinhaClass{}
	for _, l := range ls {
		if lider[l.Conf] == nil {
			lider[l.Conf] = l
		}
		pc[l.Conf]++
		pd[l.Div]++
		l.PosC, l.PosD = pc[l.Conf], pd[l.Div]
		x := lider[l.Conf]
		l.GB = float64((x.V-l.V)+(l.D-x.D)) / 2
	}
	return ls
}

func Ordenar(ls []*LinhaClass) {
	cp := func(l *LinhaClass) float64 { return float64(l.CV) / math.Max(1, float64(l.CV+l.CD)) }
	sort.SliceStable(ls, func(a, b int) bool {
		x, y := ls[a], ls[b]
		if x.Pct != y.Pct {
			return x.Pct > y.Pct
		}
		if cp(x) != cp(y) {
			return cp(x) > cp(y)
		}
		if x.saldoT != y.saldoT {
			return x.saldoT > y.saldoT
		}
		return x.Time < y.Time
	})
	// Confronto direto só decide empates de exatamente dois times da mesma conferência.
	for i := 0; i+1 < len(ls); i++ {
		x, y := ls[i], ls[i+1]
		n := 0
		for _, l := range ls {
			if l.Pct == x.Pct && l.Conf == x.Conf {
				n++
			}
		}
		if x.Pct == y.Pct && x.Conf == y.Conf && n == 2 && x.hh[y.Time][0] < x.hh[y.Time][1] {
			ls[i], ls[i+1] = y, x
		}
	}
}

type StatEquipe struct {
	Time  int64          `json:"time"`
	Sigla string         `json:"sigla"`
	Nome  string         `json:"nome"`
	V     map[string]any `json:"v"`
}

// Equipes calcula ratings, Four Factors e médias por equipe no recorte.
func (t *Temporada) Equipes(r Recorte) []StatEquipe {
	return memo(t, "equipes"+r.chave(), func() []StatEquipe {
		s := t.selecionar(r)
		tj := t.TimeJogo()
		eu, el, q := map[int64]*Soma{}, map[int64]*Soma{}, map[int64]*Quadra{}
		entra := map[string][2]bool{}
		for id := range t.Eq {
			eu[id], el[id], q[id] = &Soma{}, &Soma{}, &Quadra{}
		}
		for i := range t.Jogos {
			j := &t.Jogos[i]
			c, f := s.entra(j, j.Casa), s.entra(j, j.Fora)
			entra[j.ID] = [2]bool{c, f}
			x := tj[j.ID]
			if x == nil || x[j.Casa] == nil || x[j.Fora] == nil {
				continue
			}
			if c && eu[j.Casa] != nil {
				eu[j.Casa].Somar(*x[j.Casa])
				el[j.Casa].Somar(*x[j.Fora])
			}
			if f && eu[j.Fora] != nil {
				eu[j.Fora].Somar(*x[j.Fora])
				el[j.Fora].Somar(*x[j.Casa])
			}
		}
		pos, _ := t.Posses()
		for i := range pos {
			p := &pos[i]
			j := t.JogoIdx[p.Jogo]
			e := entra[p.Jogo]
			if j == nil {
				continue
			}
			for _, tm := range []int64{p.Atk, p.Def} {
				if q[tm] != nil && ((tm == j.Casa && e[0]) || (tm == j.Fora && e[1])) {
					q[tm].add(p, tm == p.Atk)
				}
			}
		}
		var out []StatEquipe
		for id, a := range eu {
			if a.J == 0 {
				continue
			}
			o, n := el[id], float64(a.J)
			v := map[string]float64{"j": n, "v": float64(a.V), "d": n - float64(a.V), "vit": 100 * float64(a.V) / n,
				"pts": a.PTS / n, "ptsc": o.PTS / n, "saldo": (a.PTS - o.PTS) / n, "reb": (a.ORB + a.DRB) / n, "ast": a.AST / n, "stl": a.STL / n, "blk": a.BLK / n, "tov": a.TOV / n,
				"fg": 100 * Div(a.FGM, a.FGA), "fg3": 100 * Div(a.FG3M, a.FG3A), "ft": 100 * Div(a.FTM, a.FTA), "ts": TS(a.PTS, a.FGA, a.FTA), "tpar": 100 * Div(a.FG3A, a.FGA),
				"ortg": q[id].ORtg(), "drtg": q[id].DRtg(), "net": q[id].Net(), "pace": 2880 * Div(q[id].PA+q[id].PD, 2*q[id].Seg),
				"efg": 100 * Div(a.FGM+.5*a.FG3M, a.FGA), "tovp": 100 * Div(a.TOV, a.FGA+.44*a.FTA+a.TOV), "orbp": 100 * Div(a.ORB, a.ORB+o.DRB), "ftr": Div(a.FTM, a.FGA),
				"oefg": 100 * Div(o.FGM+.5*o.FG3M, o.FGA), "otovp": 100 * Div(o.TOV, o.FGA+.44*o.FTA+o.TOV), "drbp": 100 * Div(a.DRB, a.DRB+o.ORB), "oftr": Div(o.FTM, o.FGA)}
			e := t.Eq[id]
			out = append(out, StatEquipe{id, e.Sigla, e.Nome, Limpar(v)})
		}
		sort.Slice(out, func(a, b int) bool {
			if x, y := f64(out[a].V["net"]), f64(out[b].V["net"]); x != y {
				return x > y
			}
			return out[a].Time < out[b].Time
		})
		return out
	})
}

func f64(v any) float64 {
	if x, ok := v.(float64); ok {
		return x
	}
	return math.Inf(-1)
}

// TSLiga é o TS% de toda a liga no recorte da fase e do corte.
func (t *Temporada) TSLiga(r Recorte) float64 {
	return memo(t, "tsliga"+r.Fase+r.Corte, func() float64 {
		var s Soma
		rr := Recorte{Fase: r.Fase, Corte: r.Corte}
		for id, m := range t.TimeJogo() {
			if rr.Visivel(t.JogoIdx[id]) {
				for _, x := range m {
					s.Somar(*x)
				}
			}
		}
		return TS(s.PTS, s.FGA, s.FTA)
	})
}
