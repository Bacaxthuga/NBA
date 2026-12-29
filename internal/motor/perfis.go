package motor

import (
	"math"
	"sort"
	"strings"

	"quadranba/internal/base"
)

// Tabela traz as métricas de todos os jogadores do recorte com percentis entre
// os de mesma posição ampla e mínimo de minutos.
type LinhaTabela struct {
	PID   int64          `json:"pid"`
	Nome  string         `json:"nome"`
	Time  int64          `json:"time"`
	Times []int64        `json:"times"`
	Pos   string         `json:"pos"`
	Idade int            `json:"idade"`
	Alt   float64        `json:"alt"`
	V     map[string]any `json:"v"`
	brut  map[string]float64
	l     *Linha
}

func (t *Temporada) refData(r Recorte) string {
	if d := t.DadosAte(r); d != "" {
		return d
	}
	return itoa(t.Ano+1) + "-02-01"
}

func (t *Temporada) Tabela(r Recorte, modo string) []LinhaTabela {
	return memo(t, "tabela"+modo+r.chave(), func() []LinhaTabela {
		ls := t.Linhas(r)
		liga := t.TSLiga(r)
		zz := t.porZona(r)
		data := t.refData(r)
		imp := map[int64]base.Impacto{}
		if r.Corte == "" && (r.Periodo == "" || r.Periodo == "tudo") && (r.Fase == base.Regular || r.Fase == base.Playoff) {
			for _, i := range t.Imp {
				if i.Fase == r.Fase {
					imp[i.PID] = i
				}
			}
		}
		out := make([]LinhaTabela, 0, len(ls))
		for pid, l := range ls {
			v := Valores(l)
			v["tsrel"] = v["ts"] - liga
			for k, x := range zz[pid] {
				v[k] = x
			}
			for _, k := range []string{"rapm", "orapm", "drapm", "bpm", "obpm", "dbpm", "war"} {
				v[k] = math.NaN()
			}
			if i, ok := imp[pid]; ok {
				v["rapm"], v["orapm"], v["drapm"], v["bpm"], v["obpm"], v["dbpm"], v["war"] = i.RAPM, i.ORAPM, i.DRAPM, i.BPM, i.OBPM, i.DBPM, i.WAR
			}
			v = Modo(v, modo)
			x := LinhaTabela{PID: pid, Nome: l.Nome, Times: l.Times, Time: l.Times[len(l.Times)-1], Pos: t.PosAmpla(pid), V: Limpar(v), brut: v, l: l}
			if c := t.Cad[pid]; c != nil {
				x.Idade, x.Alt = Idade(c.Nasc, data), c.Altura
			}
			out = append(out, x)
		}
		sort.Slice(out, func(a, b int) bool {
			if out[a].brut["pts"] != out[b].brut["pts"] {
				return out[a].brut["pts"] > out[b].brut["pts"]
			}
			return out[a].PID < out[b].PID
		})
		return out
	})
}

// porZona resume a dieta de arremessos de cada atleta: parcela e acerto.
func (t *Temporada) porZona(r Recorte) map[int64]map[string]float64 {
	arr, err := t.Arremessos()
	if err != nil {
		return nil
	}
	sel := map[string]map[int64]bool{}
	s := t.selecionar(r)
	for pid := range t.AtuPID {
		for _, a := range t.atuacoes(s, pid) {
			if sel[a.Jogo] == nil {
				sel[a.Jogo] = map[int64]bool{}
			}
			sel[a.Jogo][pid] = true
		}
	}
	x := map[int64]map[string]*Taxa{}
	add := func(p int64, k string, m bool) {
		if x[p] == nil {
			x[p] = map[string]*Taxa{}
		}
		if x[p][k] == nil {
			x[p][k] = &Taxa{}
		}
		x[p][k].T++
		if m {
			x[p][k].C++
		}
	}
	for i := range arr {
		a := &arr[i]
		if !sel[a.Jogo][a.PID] {
			continue
		}
		add(a.PID, "tot", a.Made)
		switch {
		case a.Zona == base.ZRestrita:
			add(a.PID, "aro", a.Made)
		case a.Zona == base.ZGarrafao || strings.HasPrefix(a.Zona, "Meia"):
			add(a.PID, "media", a.Made)
		case strings.HasPrefix(a.Zona, "Canto"):
			add(a.PID, "canto", a.Made)
		}
		if a.Val == 3 {
			switch Finalizacao(a.Tipo) {
			case "Pull-up", "Step back":
				add(a.PID, "pull3", a.Made)
			}
			if tp := strings.ToLower(a.Tipo); strings.Contains(tp, "running") || strings.Contains(tp, "fade") || strings.Contains(tp, "turnaround") {
				add(a.PID, "mov3", a.Made)
			}
		}
	}
	out := map[int64]map[string]float64{}
	for p, m := range x {
		o := map[string]float64{}
		for _, k := range []string{"aro", "media", "canto", "pull3", "mov3"} {
			c := m[k]
			if c == nil {
				c = &Taxa{}
			}
			o["f"+k] = 100 * Div(c.T, m["tot"].T)
			o["p"+k] = 100 * c.P()
		}
		out[p] = o
	}
	return out
}

type Percentis struct {
	Pos   string         `json:"pos"`
	N     int            `json:"n"`
	Min   float64        `json:"minMinutos"`
	P     map[string]any `json:"p"`
	Medio map[string]any `json:"medio"`
}

var menorMelhor = map[string]bool{"tov": true, "tovp": true, "pf": true, "drtg": true}

// PercentisDe compara com atletas da mesma posição ampla e o mínimo de minutos.
func (t *Temporada) PercentisDe(pid int64, r Recorte, modo string, minMin float64) *Percentis {
	tab := t.Tabela(r, modo)
	var eu *LinhaTabela
	for i := range tab {
		if tab[i].PID == pid {
			eu = &tab[i]
		}
	}
	if eu == nil {
		return nil
	}
	p := &Percentis{Pos: eu.Pos, Min: minMin, P: map[string]any{}, Medio: map[string]any{}}
	grupo := []*LinhaTabela{}
	for i := range tab {
		if tab[i].PID != pid && t.EhDaPosicao(tab[i].PID, eu.Pos) && tab[i].brut["mint"] >= minMin {
			grupo = append(grupo, &tab[i])
		}
	}
	p.N = len(grupo)
	for k, x := range eu.brut {
		var vs []float64
		for _, g := range grupo {
			if y := g.brut[k]; !math.IsNaN(y) && !math.IsInf(y, 0) {
				vs = append(vs, y)
			}
		}
		sort.Float64s(vs)
		q := Percentil(vs, x)
		if menorMelhor[k] {
			q = 100 - q
		}
		p.P[k], p.Medio[k] = Num(q), Num(Quantil(vs, .5))
	}
	return p
}

type criterio struct {
	met  string
	peso float64
}

type Arquetipo struct {
	Nome string
	Pos  string // posições amplas aceitas
	Cs   []criterio
}

// Arquetipos e os indicadores que os justificam. Peso negativo favorece valores baixos.
var Arquetipos = []Arquetipo{
	{"3&D", "GF", []criterio{{"fg3a", 1}, {"fg3", 1}, {"stlp", 1}, {"usg", -.7}, {"drtg", .6}}},
	{"Protetor de aro", "FC", []criterio{{"blkp", 2}, {"drbp", .7}, {"drtg", .8}}},
	{"Stretch Big", "FC", []criterio{{"fg3a", 1.5}, {"fg3", 1}, {"rebp", .6}}},
	{"Criador principal", "GF", []criterio{{"usg", 1.2}, {"astp", 1.5}, {"min", .6}}},
	{"Criador secundário", "GF", []criterio{{"astp", 1}, {"ts", .7}, {"asttov", .7}, {"usg", -.2}}},
	{"Infiltrador", "GF", []criterio{{"faro", 1.2}, {"ftr", 1}, {"paro", .7}}},
	{"Criador de arremessos", "GF", []criterio{{"usg", 1}, {"fmedia", 1}, {"fpull3", 1}, {"ts", .4}}},
	{"Pivô organizador", "C", []criterio{{"astp", 2}, {"asttov", .8}, {"rebp", .4}}},
	{"Arremessador em movimento", "GF", []criterio{{"fmov3", 1.5}, {"fg3", 1}, {"fg3a", 1}}},
	{"Ala completo", "F", []criterio{{"pts", 1}, {"reb", 1}, {"ast", 1}, {"stl", .6}, {"ts", .5}}},
	{"Reboteiro", "GFC", []criterio{{"orbp", 1}, {"drbp", 1.3}}},
	{"Armador de controle", "G", []criterio{{"asttov", 1.5}, {"astp", 1}, {"tovp", .8}}},
	{"Finalizador", "GFC", []criterio{{"paro", 1}, {"faro", 1}, {"efg", 1}, {"usg", -.4}}},
	{"Pontuador do banco", "GFC", []criterio{{"pts", 1.2}, {"usg", 1}, {"ts", .5}}},
	{"Defensor de perímetro", "GF", []criterio{{"stlp", 1.5}, {"drtg", 1}, {"pf", .4}}},
}

type Encaixe struct {
	Nome   string           `json:"nome"`
	Nota   any              `json:"nota"`
	Provas []map[string]any `json:"provas"`
}

// PerfisDe pontua cada arquétipo pela média ponderada dos percentis por 36 minutos.
func (t *Temporada) PerfisDe(pid int64, r Recorte, minMin float64) ([]Encaixe, *Percentis) {
	p := t.PercentisDe(pid, r, "p36", minMin)
	if p == nil {
		return nil, nil
	}
	l := t.Linhas(r)[pid]
	out := []Encaixe{}
	for _, a := range Arquetipos {
		if !strings.Contains(a.Pos, p.Pos) || p.Pos == "" {
			continue
		}
		if a.Nome == "Pontuador do banco" && l.Total.Tit*2 > l.Total.J {
			continue
		}
		s, w := 0., 0.
		e := Encaixe{Nome: a.Nome}
		for _, c := range a.Cs {
			q, ok := p.P[c.met].(float64)
			if !ok {
				continue
			}
			x := q
			if c.peso < 0 {
				x = 100 - q
			}
			s += math.Abs(c.peso) * x
			w += math.Abs(c.peso)
			e.Provas = append(e.Provas, map[string]any{"met": c.met, "pct": Num(q), "inverso": c.peso < 0})
		}
		e.Nota = Num(Div(s, w))
		out = append(out, e)
	}
	ordenarPor(out, func(e Encaixe) float64 { return -f64(e.Nota) })
	return out, p
}

// Consistencia: desvio do Game Score jogo a jogo, dividido pela média.
func (t *Temporada) Consistencia(pid int64, r Recorte) (float64, int) {
	as := t.Atuacoes(pid, r)
	s, s2 := 0., 0.
	for _, a := range as {
		var x Soma
		x.Add(a, false)
		g := GameScore(&x)
		s += g
		s2 += g * g
	}
	n := float64(len(as))
	if n < 5 || s <= 0 {
		return math.NaN(), len(as)
	}
	m := s / n
	return math.Sqrt(math.Max(0, s2/n-m*m)) / m, len(as)
}
