package motor

import (
	"math"
	"math/rand/v2"
	"sort"

	"quadranba/internal/base"
)

type ProjTime struct {
	Time     int64  `json:"time"`
	Sigla    string `json:"sigla"`
	Nome     string `json:"nome"`
	Conf     string `json:"conf"`
	V        int    `json:"v"`
	D        int    `json:"d"`
	VMedia   any    `json:"vMedia"`
	VP10     any    `json:"vP10"`
	VP90     any    `json:"vP90"`
	Forca    any    `json:"forca"`
	Dificul  any    `json:"dificuldade"`
	Restam   int    `json:"restam"`
	Pos      []any  `json:"pos"` // chance de terminar em cada posição da conferência
	Direto   any    `json:"direto"`
	PlayIn   any    `json:"playin"`
	Playoffs any    `json:"playoffs"`
	Semi     any    `json:"semi"`
	FinalC   any    `json:"finalConf"`
	Final    any    `json:"final"`
	Titulo   any    `json:"titulo"`
}

type ProjTemporada struct {
	Times  []ProjTime `json:"times"`
	N      int        `json:"n"`
	Corte  string     `json:"corte"`
	Metodo string     `json:"metodo"`
}

// SimularTemporada joga o calendário restante n vezes. A cada cenário a força
// de cada equipe recebe um erro, para refletir a incerteza da estimativa.
func (a *Acervo) SimularTemporada(t *Temporada, corte string, n int, sem uint64) *ProjTemporada {
	ref := Somar(corte, 1)
	if corte == "" {
		corte = t.DadosAte(Recorte{Fase: base.Regular})
		ref = Somar(corte, 1)
	}
	f := a.ForcaEm(t, ref)
	cl := t.Classificacao(corte)
	ix := map[int64]int{}
	for i, l := range cl {
		ix[l.Time] = i
	}
	nt := len(cl)
	type rj struct{ c, f int }
	var rest []rj
	restam, dif := make([]int, nt), make([]float64, nt)
	fr := make([]float64, nt)
	for i, l := range cl {
		fr[i] = f.Atk[l.Time] + f.Def[l.Time]
	}
	for i := range t.Jogos {
		j := &t.Jogos[i]
		if j.Fase != base.Regular || (j.Final && j.Data <= corte) || (j.Data <= corte && !j.Final && j.Data < t.Manifesto.DadosAte) {
			continue
		}
		c, ok1 := ix[j.Casa]
		o, ok2 := ix[j.Fora]
		if !ok1 || !ok2 {
			continue
		}
		rest = append(rest, rj{c, o})
		restam[c]++
		restam[o]++
		dif[c] += fr[o]
		dif[o] += fr[c]
	}
	rng := rand.New(rand.NewPCG(sem, 82))
	vs := make([][]float64, nt)
	pos := make([][]int, nt)
	conta := make([][7]int, nt)
	for i := range pos {
		pos[i] = make([]int, 16)
	}
	fx := make([]float64, nt)
	v := make([]int, nt)
	cv := make([]float64, nt)
	ganha := func(c, o int, mando float64) bool {
		return fx[c]-fx[o]+mando+rng.NormFloat64()*f.Sigma > 0
	}
	serie := func(alto, baixo int) int { // melhor de sete, mando 2-2-1-1-1
		x, y := 0, 0
		for g := 0; ; g++ {
			m := f.Mando
			if g == 2 || g == 3 || g == 5 {
				m = -m
			}
			if ganha(alto, baixo, m) {
				x++
			} else {
				y++
			}
			if x == 4 {
				return alto
			}
			if y == 4 {
				return baixo
			}
		}
	}
	confs := []string{"East", "West"}
	for s := 0; s < n; s++ {
		for i := range fx {
			dp := 2.2 / math.Sqrt(1+float64(cl[i].V+cl[i].D)/25)
			fx[i] = fr[i] + rng.NormFloat64()*(dp+.8)
			v[i] = cl[i].V
			cv[i] = rng.Float64()*.4 + float64(cl[i].CV)/math.Max(1, float64(cl[i].CV+cl[i].CD))*.5
		}
		for _, g := range rest {
			if ganha(g.c, g.f, f.Mando) {
				v[g.c]++
			} else {
				v[g.f]++
			}
		}
		var camp [2]int
		for ci, c := range confs {
			var g []int
			for i := range cl {
				if cl[i].Conf == c {
					g = append(g, i)
				}
			}
			sort.Slice(g, func(x, y int) bool {
				return float64(v[g[x]])+cv[g[x]]*.9 > float64(v[g[y]])+cv[g[y]]*.9
			})
			for p, i := range g {
				pos[i][p]++
				if p < 6 {
					conta[i][0]++
				} else if p < 10 {
					conta[i][1]++
				}
			}
			if len(g) < 10 {
				continue
			}
			sd := append([]int{}, g[:8]...)
			// Play-in: 7×8; 9×10; perdedor do primeiro contra vencedor do segundo.
			s7, l7 := g[6], g[7]
			if !ganha(g[6], g[7], f.Mando) {
				s7, l7 = l7, s7
			}
			w9 := g[8]
			if !ganha(g[8], g[9], f.Mando) {
				w9 = g[9]
			}
			s8 := l7
			if !ganha(l7, w9, f.Mando) {
				s8 = w9
			}
			sd[6], sd[7] = s7, s8
			for _, i := range sd {
				conta[i][2]++
			}
			ord := map[int]int{}
			for p, i := range sd {
				ord[i] = p
			}
			jogar := func(x, y int) int {
				if ord[x] > ord[y] {
					x, y = y, x
				}
				return serie(x, y)
			}
			a1, a2 := jogar(sd[0], sd[7]), jogar(sd[3], sd[4])
			b1, b2 := jogar(sd[1], sd[6]), jogar(sd[2], sd[5])
			for _, i := range []int{a1, a2, b1, b2} {
				conta[i][3]++
			}
			x, y := jogar(a1, a2), jogar(b1, b2)
			conta[x][4]++
			conta[y][4]++
			camp[ci] = jogar(x, y)
			conta[camp[ci]][5]++
		}
		x, y := camp[0], camp[1]
		if v[y] > v[x] {
			x, y = y, x
		}
		conta[serie(x, y)][6]++
		for i := range v {
			vs[i] = append(vs[i], float64(v[i]))
		}
	}
	p := &ProjTemporada{N: n, Corte: corte, Metodo: "Força das equipes pelo modelo de ataque e defesa, com erro sorteado por cenário; diferença de cada jogo com desvio de 13 pontos. Empates usam o aproveitamento atual na conferência e sorteio (simplificação das regras oficiais). Play-in de 7º a 10º e séries melhor de sete com mando 2-2-1-1-1."}
	for i, l := range cl {
		sort.Float64s(vs[i])
		q := func(k int) any { return Num(100 * float64(conta[i][k]) / float64(n)) }
		x := ProjTime{Time: l.Time, Sigla: l.Sigla, Nome: l.Nome, Conf: l.Conf, V: l.V, D: l.D, VMedia: Num(media(vs[i])), VP10: Num(Quantil(vs[i], .1)), VP90: Num(Quantil(vs[i], .9)),
			Forca: Num(fr[i]), Restam: restam[i], Dificul: Num(Div(dif[i], float64(restam[i]))), Direto: q(0), PlayIn: q(1), Playoffs: q(2), Semi: q(3), FinalC: q(4), Final: q(5), Titulo: q(6)}
		for k := 0; k < 15; k++ {
			x.Pos = append(x.Pos, Num(100*float64(pos[i][k])/float64(n)))
		}
		p.Times = append(p.Times, x)
	}
	ordenarPor(p.Times, func(x ProjTime) float64 { return -f64(x.VMedia) })
	return p
}
