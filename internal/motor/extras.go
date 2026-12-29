package motor

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"quadranba/internal/base"
)

// ---------- Rotação ----------

type PedidoRot struct {
	Time      int64         `json:"time"`
	Objetivo  string        `json:"objetivo"`
	Limites   map[int64]int `json:"limites"` // minutos máximos por atleta
	Poupar    []int64       `json:"poupar"`
	Fecham    []int64       `json:"fecham"`
	MaxPadrao int           `json:"maxPadrao"`
	Tamanho   int           `json:"tamanho"` // atletas na rotação; 0 usa dez
}

type AtletaRot struct {
	PID    int64  `json:"pid"`
	Nome   string `json:"nome"`
	Pos    string `json:"pos"`
	Min    int    `json:"min"`
	Nota   any    `json:"nota"`
	Blocos []bool `json:"blocos"`
}

type Rotacao struct {
	Atletas []AtletaRot `json:"atletas"`
	Blocos  [][]int64   `json:"blocos"`
	Media   any         `json:"notaMedia"`
	Notas   []any       `json:"notas"` // média dos cinco em cada bloco
	Metodo  string      `json:"metodo"`
}

var pesosObj = map[string][]criterio{
	"equilibrio": {{"gs", 1}, {"net", 1}, {"ts", .5}}, "ataque": {{"ortg", 1}, {"ts", 1}, {"pts", 1}}, "defesa": {{"drtg", 1.2}, {"stlp", .8}, {"blkp", .8}, {"drbp", .4}},
	"tres": {{"fg3m", 1.4}, {"fg3", 1}}, "rebotes": {{"orbp", 1}, {"drbp", 1}}, "criacao": {{"astp", 1.4}, {"asttov", .7}, {"usg", .3}}, "juventude": {{"gs", .5}},
}

// MontarRotacao reparte 16 blocos de três minutos. Primeiro define a carga de
// cada atleta pela nota no objetivo; depois agenda os blocos sem repetir atletas.
func (t *Temporada) MontarRotacao(p PedidoRot, r Recorte) (*Rotacao, error) {
	if p.MaxPadrao == 0 {
		p.MaxPadrao = 36
	}
	cs, ok := pesosObj[p.Objetivo]
	if !ok {
		return nil, errors.New("objetivo desconhecido")
	}
	poupar := map[int64]bool{}
	for _, x := range p.Poupar {
		poupar[x] = true
	}
	tab := t.Tabela(r, "p36")
	type at struct {
		l       *LinhaTabela
		nota    float64
		teto, n int
		fecha   bool
	}
	var as []*at
	ref := t.refData(r)
	lim := map[string][]float64{}
	for i := range tab {
		if tab[i].brut["mint"] >= 100 {
			for _, c := range cs {
				if v := tab[i].brut[c.met]; !math.IsNaN(v) {
					lim[c.met] = append(lim[c.met], v)
				}
			}
		}
	}
	for k := range lim {
		sort.Float64s(lim[k])
	}
	for i := range tab {
		l := &tab[i]
		if tm, _ := t.ultimoTime(l.PID, Somar(ref, 1)); tm != p.Time || poupar[l.PID] || l.brut["mint"] < 40 {
			continue
		}
		a := &at{l: l, teto: min(p.MaxPadrao, 48) / 3}
		if v, ok := p.Limites[l.PID]; ok {
			a.teto = max(0, min(v, 48)) / 3
		}
		s, w := 0., 0.
		for _, c := range cs {
			q := Percentil(lim[c.met], l.brut[c.met])
			if math.IsNaN(q) {
				q = 25
			}
			if menorMelhor[c.met] {
				q = 100 - q
			}
			s += c.peso * q
			w += c.peso
		}
		a.nota = s / w
		if p.Objetivo == "juventude" {
			a.nota = .4*a.nota + .6*math.Max(0, 100-float64(l.Idade-19)*7)
		}
		conf := l.brut["mint"] / (l.brut["mint"] + 250) // pouca amostra pesa menos
		a.nota = conf*a.nota + (1-conf)*30
		as = append(as, a)
	}
	// Só entram os melhores no objetivo, mais quem fecha o jogo. Se os limites de
	// minutos não fecharem os 240, a rotação cresce até fechar.
	if p.Tamanho == 0 {
		p.Tamanho = 10
	}
	sort.SliceStable(as, func(a, b int) bool {
		if x, y := slices.Contains(p.Fecham, as[a].l.PID), slices.Contains(p.Fecham, as[b].l.PID); x != y {
			return x
		}
		return as[a].nota > as[b].nota
	})
	for soma, i := 0, 0; i < len(as); i++ {
		if i >= max(5, p.Tamanho) && soma >= 80 {
			as = as[:i]
			break
		}
		soma += min(as[i].teto, 16)
	}
	por := map[int64]*at{}
	cap := 0
	for _, a := range as {
		por[a.l.PID] = a
		cap += min(a.teto, 16)
	}
	if len(as) < 5 || cap < 80 {
		return nil, fmt.Errorf("restrições inviáveis: os atletas disponíveis somam no máximo %d dos 240 minutos necessários", cap*3)
	}
	if len(p.Fecham) > 5 {
		return nil, errors.New("restrições inviáveis: só cinco atletas podem fechar a partida")
	}
	for _, f := range p.Fecham {
		a := por[f]
		if a == nil {
			return nil, errors.New("restrições inviáveis: um dos atletas escolhidos para fechar está poupado ou sem minutos no recorte")
		}
		if a.teto < 2 {
			return nil, fmt.Errorf("restrições inviáveis: %s precisa de ao menos 6 minutos para fechar a partida", a.l.Nome)
		}
		a.fecha, a.n = true, 2
	}
	tot := 2 * len(p.Fecham)
	for tot < 80 { // rendimento decrescente evita concentrar tudo nos titulares
		var m *at
		mv := math.Inf(-1)
		for _, a := range as {
			if a.n < min(a.teto, 16) {
				if v := a.nota - 4.2*float64(a.n); v > mv {
					m, mv = a, v
				}
			}
		}
		m.n++
		tot++
	}
	sort.SliceStable(as, func(a, b int) bool { return as[a].n > as[b].n })
	resta := map[*at]int{}
	seq := map[*at]int{}
	x := &Rotacao{Blocos: make([][]int64, 16), Metodo: "Nota pelo percentil na liga dos indicadores do objetivo, por 36 minutos, encolhida quando há poucos minutos. A carga cresce até o teto com rendimento decrescente. Os blocos equilibram a força dos cinco em quadra, evitam mais de 12 minutos seguidos e entradas de um bloco só, mantêm armação e garrafão quando o elenco permite e guardam os melhores para o fim."}
	usa := map[*at][]bool{}
	for _, a := range as {
		resta[a] = a.n
		usa[a] = make([]bool, 16)
		if a.fecha {
			usa[a][14], usa[a][15] = true, true
			resta[a] -= 2
		}
	}
	// Os blocos finais completam-se primeiro; os demais seguem a necessidade.
	marcar := func(b int, livres int) {
		var c []*at
		for _, a := range as {
			if !usa[a][b] && resta[a] > 0 {
				c = append(c, a)
			}
		}
		cheios := 0
		for _, a := range as {
			if usa[a][b] {
				cheios++
			}
		}
		pr := func(a *at) float64 {
			v := float64(resta[a]) / float64(livres)
			if v >= 1 {
				return 100 + v
			}
			if b == 0 && a.l.brut["tit"] > a.l.brut["j"]/2 {
				v += .5
			}
			if seq[a] >= 3 {
				v -= .35
			}
			return v
		}
		sort.SliceStable(c, func(i, j int) bool { return pr(c[i]) > pr(c[j]) })
		for _, a := range c[:min(5-cheios, len(c))] {
			usa[a][b] = true
			resta[a]--
		}
	}
	marcar(15, 16)
	marcar(14, 15)
	for b := 0; b < 14; b++ {
		marcar(b, 14-b)
		for _, a := range as {
			if usa[a][b] {
				seq[a]++
			} else {
				seq[a] = 0
			}
		}
	}
	v := make([]vaga, len(as))
	for i, a := range as {
		v[i] = vaga{usa: usa[a], nota: a.nota, armador: strings.Contains(a.l.Pos, "G"), grande: strings.ContainsAny(a.l.Pos, "FC"), titular: a.l.brut["tit"] > a.l.brut["j"]/2, fecha: a.fecha}
	}
	equilibrar(v)
	s := 0.
	notas := make([]float64, 16)
	for _, a := range as {
		if a.n == 0 {
			continue
		}
		n := 0
		for b, u := range usa[a] {
			if u {
				x.Blocos[b] = append(x.Blocos[b], a.l.PID)
				notas[b] += a.nota / 5
				n++
			}
		}
		s += a.nota * float64(n)
		x.Atletas = append(x.Atletas, AtletaRot{a.l.PID, a.l.Nome, a.l.Pos, n * 3, Num(a.nota), usa[a]})
	}
	for _, b := range x.Blocos {
		if len(b) != 5 {
			return nil, errors.New("não foi possível agendar os blocos com estas restrições")
		}
	}
	x.Media = Num(s / 80)
	for _, n := range notas {
		x.Notas = append(x.Notas, Num(n))
	}
	return x, nil
}

type vaga struct {
	usa                             []bool
	nota                            float64
	armador, grande, titular, fecha bool
}

// custoBloco mede um quinteto: quanto ele se afasta da força média, mais no
// começo e no fim do jogo, e se falta alguém para armar ou para o garrafão.
func custoBloco(v []vaga, b int, media float64) float64 {
	q, arm, gra, tit := 0., 0, 0, 0
	for i := range v {
		if v[i].usa[b] {
			q += v[i].nota / 5
			if v[i].armador {
				arm++
			}
			if v[i].grande {
				gra++
			}
			if v[i].titular {
				tit++
			}
		}
	}
	c := (q - media) * (q - media)
	switch {
	case b >= 14: // os dois últimos blocos pedem o quinteto mais forte
		c = -12 * (q - media)
	case b == 0:
		c -= 12 * float64(tit)
	}
	if arm == 0 {
		c += 60
	}
	if gra == 0 {
		c += 60
	}
	return c
}

// custoAtleta pesa o desgaste: sequências acima de 12 minutos e entradas curtas.
// O intervalo entre o 2º e o 3º quarto também descansa.
func custoAtleta(u []bool) float64 {
	c, seq := 0., 0
	for b := 0; b <= 16; b++ {
		if b < 16 && u[b] && b != 8 {
			seq++
			continue
		}
		if seq > 4 {
			c += 40 * float64(seq-4)
		} else if seq == 1 && b != 16 {
			c += 14
		}
		if seq = 0; b < 16 && u[b] {
			seq = 1
		}
	}
	return c
}

// equilibrar troca atletas entre blocos enquanto o custo cair. Cada troca mantém
// cinco por bloco e os minutos de cada um; quem fecha não sai do fim.
func equilibrar(v []vaga) {
	soma, n := 0., 0.
	for i := range v {
		for _, u := range v[i].usa {
			if u {
				soma += v[i].nota
				n++
			}
		}
	}
	media := soma / n
	for passo := 0; passo < 400; passo++ {
		melhor, mp, mq, ma, mb := -1e-6, 0, 0, -1, 0
		for a := 0; a < 16; a++ {
			for b := a + 1; b < 16; b++ {
				antes := custoBloco(v, a, media) + custoBloco(v, b, media)
				for p := range v {
					if !v[p].usa[a] || v[p].usa[b] || v[p].fecha && a >= 14 {
						continue
					}
					for q := range v {
						if !v[q].usa[b] || v[q].usa[a] || v[q].fecha && b >= 14 {
							continue
						}
						d := -antes - custoAtleta(v[p].usa) - custoAtleta(v[q].usa)
						v[p].usa[a], v[p].usa[b], v[q].usa[a], v[q].usa[b] = false, true, true, false
						d += custoBloco(v, a, media) + custoBloco(v, b, media) + custoAtleta(v[p].usa) + custoAtleta(v[q].usa)
						v[p].usa[a], v[p].usa[b], v[q].usa[a], v[q].usa[b] = true, false, false, true
						if d < melhor {
							melhor, mp, mq, ma, mb = d, p, q, a, b
						}
					}
				}
			}
		}
		if ma < 0 {
			return
		}
		v[mp].usa[ma], v[mp].usa[mb], v[mq].usa[ma], v[mq].usa[mb] = false, true, true, false
	}
}

// ---------- Técnicos e arbitragem ----------

type LinhaTec struct {
	Time     int64          `json:"time"`
	Sigla    string         `json:"sigla"`
	Tecnicos []string       `json:"tecnicos"`
	Certo    bool           `json:"certo"`
	V        map[string]any `json:"v"`
}

func (t *Temporada) Tecnicos(r Recorte) []LinhaTec {
	s := t.selecionar(r)
	type ac struct{ j, rot, ptsB, pts, segB, seg, to, toP, tod, todP, n, nP float64 }
	m := map[int64]*ac{}
	for i := range t.Jogos {
		j := &t.Jogos[i]
		for _, tm := range []int64{j.Casa, j.Fora} {
			if !s.entra(j, tm) || t.Eq[tm] == nil {
				continue
			}
			if m[tm] == nil {
				m[tm] = &ac{}
			}
			c := m[tm]
			c.j++
			for _, a := range t.AtuJogo[j.ID] {
				if a.Time != tm {
					continue
				}
				if a.Seg >= 600 {
					c.rot++
				}
				c.pts += float64(a.PTS)
				c.seg += float64(a.Seg)
				if !a.Titular {
					c.ptsB += float64(a.PTS)
					c.segB += float64(a.Seg)
				}
			}
		}
	}
	pos, _ := t.Posses()
	for i := range pos {
		p := &pos[i]
		j := t.JogoIdx[p.Jogo]
		if !p.Vale {
			continue
		}
		if c := m[p.Atk]; c != nil && s.entra(j, p.Atk) {
			if p.Orig == "OffTimeout" {
				c.to++
				c.toP += float64(p.Pts)
			}
			c.n++
			c.nP += float64(p.Pts)
		}
		if c := m[p.Def]; c != nil && p.Orig == "OffTimeout" && s.entra(j, p.Def) {
			c.tod++
			c.todP += float64(p.Pts)
		}
	}
	sub := map[int64]float64{}
	for _, x := range t.Substituicoes() {
		if s.entra(t.JogoIdx[x.Jogo], x.Time) {
			sub[x.Time]++
		}
	}
	var out []LinhaTec
	for tm, c := range m {
		l := LinhaTec{Time: tm, Sigla: t.Eq[tm].Sigla, V: Limpar(map[string]float64{"j": c.j, "rot": c.rot / c.j, "banco": 100 * Div(c.ptsB, c.pts), "minbanco": 100 * Div(c.segB, c.seg),
			"subs": sub[tm] / c.j, "to": Div(c.toP, c.to), "todef": Div(c.todP, c.tod), "ton": c.to, "ppp": Div(c.nP, c.n), "tosaldo": Div(c.toP, c.to) - Div(c.todP, c.tod)})}
		for _, x := range t.Tec {
			if x.Time == tm && (x.Tipo == "Head Coach" || x.Tipo == "Interim Head Coach") {
				l.Tecnicos = append(l.Tecnicos, x.Nome)
			}
		}
		l.Certo = len(l.Tecnicos) == 1
		out = append(out, l)
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Sigla < out[b].Sigla })
	return out
}

type LinhaArb struct {
	ID   int64          `json:"id"`
	Nome string         `json:"nome"`
	V    map[string]any `json:"v"`
}

func (t *Temporada) Arbitros(r Recorte) ([]LinhaArb, map[string]any) {
	type ac struct{ j, f, fta, pts, casa float64 }
	m := map[int64]*ac{}
	nome := map[int64]string{}
	tj := t.TimeJogo()
	com := map[string]bool{}
	var liga ac
	for _, o := range t.Ofi {
		j := t.JogoIdx[o.Jogo]
		if j == nil || !r.Visivel(j) || tj[o.Jogo] == nil {
			continue
		}
		if m[o.ID] == nil {
			m[o.ID] = &ac{}
		}
		nome[o.ID] = o.Nome
		cs := []*ac{m[o.ID]}
		if !com[o.Jogo] {
			cs = append(cs, &liga)
		}
		com[o.Jogo] = true
		for _, c := range cs {
			c.j++
			for _, s := range tj[o.Jogo] {
				c.f += s.PF
				c.fta += s.FTA
				c.pts += s.PTS
			}
			if j.PC > j.PF {
				c.casa++
			}
		}
	}
	tot := 0
	for i := range t.Jogos {
		if r.Visivel(&t.Jogos[i]) {
			tot++
		}
	}
	v := func(c *ac) map[string]any {
		return Limpar(map[string]float64{"j": c.j, "faltas": Div(c.f, c.j), "fta": Div(c.fta, c.j), "pts": Div(c.pts, c.j), "casa": 100 * Div(c.casa, c.j)})
	}
	var out []LinhaArb
	for id, c := range m {
		out = append(out, LinhaArb{id, nome[id], v(c)})
	}
	sort.Slice(out, func(a, b int) bool {
		return f64(out[a].V["j"]) > f64(out[b].V["j"]) || f64(out[a].V["j"]) == f64(out[b].V["j"]) && out[a].ID < out[b].ID
	})
	return out, map[string]any{"comArbitros": len(com), "jogos": tot, "liga": v(&liga)}
}

// ---------- Prêmios ----------

type Corrida5 struct {
	Premio string           `json:"premio"`
	Metodo string           `json:"metodo"`
	Lista  []map[string]any `json:"lista"`
}

// Premios estima as corridas. São índices do aplicativo, não votos.
func (a *Acervo) Premios(t *Temporada, r Recorte) []Corrida5 {
	tab := t.Tabela(r, "jogo")
	c := a.Carreiras()
	maxJ := 0.
	for i := range tab {
		maxJ = math.Max(maxJ, tab[i].brut["j"])
	}
	type cd struct {
		l *LinhaTabela
		n float64
		d string
	}
	z := func(k string, sel func(*LinhaTabela) bool) func(*LinhaTabela) float64 {
		s, s2, n := 0., 0., 0.
		for i := range tab {
			if v := tab[i].brut[k]; sel(&tab[i]) && !math.IsNaN(v) {
				s += v
				s2 += v * v
				n++
			}
		}
		m := s / n
		dp := math.Sqrt(math.Max(1e-9, s2/n-m*m))
		return func(l *LinhaTabela) float64 {
			if v := l.brut[k]; !math.IsNaN(v) {
				return (v - m) / dp
			}
			return 0
		}
	}
	reg := func(l *LinhaTabela) bool { return l.brut["j"] >= maxJ*.6 && l.brut["min"] >= 15 }
	gs, vit, net, ts, usg := z("gs", reg), z("vit", reg), z("onoff", reg), z("ts", reg), z("usg", reg)
	stl, blk, drb, drtg := z("stlp", reg), z("blkp", reg), z("drbp", reg), z("drtg", reg)
	ult := func(nome, met string, sel func(*LinhaTabela) bool, f func(*LinhaTabela) (float64, string)) Corrida5 {
		var v []cd
		for i := range tab {
			if sel(&tab[i]) {
				n, d := f(&tab[i])
				if !math.IsNaN(n) {
					v = append(v, cd{&tab[i], n, d})
				}
			}
		}
		sort.SliceStable(v, func(a, b int) bool { return v[a].n > v[b].n })
		x := Corrida5{Premio: nome, Metodo: met, Lista: []map[string]any{}}
		for _, y := range v[:min(10, len(v))] {
			x.Lista = append(x.Lista, map[string]any{"pid": y.l.PID, "nome": y.l.Nome, "time": y.l.Time, "nota": Num(y.n), "det": y.d, "v": y.l.V})
		}
		return x
	}
	linha := func(l *LinhaTabela) string {
		return virg(fmt.Sprintf("%.1f pts, %.1f reb, %.1f ast, %.1f%% TS", l.brut["pts"], l.brut["reb"], l.brut["ast"], l.brut["ts"]))
	}
	novato := "Game Score e minutos de quem não atuou em nenhuma temporada anterior, desde 1996–97."
	semPassado := c.Falta(t.Ano) // sem as temporadas anteriores, todo veterano pareceria novato
	if semPassado {
		novato = "A corrida de novato precisa de todas as temporadas anteriores desde 1996–97. Baixe as que faltam em Tarefas e dados."
	}
	return []Corrida5{
		ult("MVP", "Game Score, vitórias, impacto dentro/fora, uso e TS%, em desvios-padrão entre quem tem ao menos 60% dos jogos.", reg, func(l *LinhaTabela) (float64, string) {
			return 1.6*gs(l) + 1*vit(l) + .4*net(l) + .3*usg(l) + .3*ts(l), linha(l)
		}),
		ult("Defensor", "Roubos por posse, tocos, rebotes defensivos e pontos sofridos por 100 posses em quadra. O último item é coletivo.", reg, func(l *LinhaTabela) (float64, string) {
			return .8*stl(l) + 1.1*blk(l) + .5*drb(l) - .9*drtg(l) + .3*vit(l), virg(fmt.Sprintf("%.1f rb, %.1f tocos, DRtg %.1f", l.brut["stl"], l.brut["blk"], l.brut["drtg"]))
		}),
		ult("Novato", novato, func(l *LinhaTabela) bool {
			for _, x := range c.PID[l.PID] {
				if int(x.Ano) < t.Ano {
					return false
				}
			}
			return l.brut["j"] >= maxJ*.4 && t.Ano > base.PrimeiraTemporada && !semPassado
		}, func(l *LinhaTabela) (float64, string) { return l.brut["gs"] + l.brut["min"]/10, linha(l) }),
		ult("Jogador que mais evoluiu", "Variação do Game Score por jogo em relação à temporada anterior, com ao menos 500 minutos nela.", reg, func(l *LinhaTabela) (float64, string) {
			for _, x := range c.Anuais(l.PID, t.Ano-1) {
				if x.Ano == t.Ano-1 && x.S.Seg >= 500*60 {
					g := GameScore(&x.S) / float64(x.S.J)
					return l.brut["gs"] - g, virg(fmt.Sprintf("Game Score de %.1f para %.1f", g, l.brut["gs"]))
				}
			}
			return math.NaN(), ""
		}),
		ult("Sexto homem", "Game Score de quem saiu do banco em mais da metade das atuações.", func(l *LinhaTabela) bool {
			return l.brut["tit"]*2 < l.brut["j"] && l.brut["j"] >= maxJ*.6
		}, func(l *LinhaTabela) (float64, string) { return l.brut["gs"], linha(l) }),
	}
}

// ---------- Plano de jogo ----------

type LinhaPlano struct {
	Tipo  string `json:"tipo"`
	Freq  any    `json:"freq"`
	PPT   any    `json:"ppt"`
	N     int    `json:"n"`
	DFreq any    `json:"dfreq"`
	DPPT  any    `json:"dppt"`
	DN    int    `json:"dn"`
	Liga  any    `json:"liga"`
	Vant  any    `json:"vantagem"`
}

// Plano cruza o ataque de uma equipe com o que a defesa adversária cede, por
// finalização, região e, com a fase inteira, por tipo de jogada.
func (t *Temporada) Plano(atk, def int64, r Recorte) (map[string][]LinhaPlano, error) {
	arr, err := t.Arremessos()
	if err != nil {
		return nil, err
	}
	s := t.selecionar(r)
	type k struct{ g, n string }
	a, d, l := map[k]*Taxa{}, map[k]*Taxa{}, map[k]*Taxa{}
	var ta, td = map[string]float64{}, map[string]float64{}
	add := func(m map[k]*Taxa, c k, p float64) {
		if m[c] == nil {
			m[c] = &Taxa{}
		}
		m[c].T++
		m[c].C += p
	}
	for i := range arr {
		x := &arr[i]
		j := t.JogoIdx[x.Jogo]
		if !r.Visivel(j) {
			continue
		}
		p := 0.
		if x.Made {
			p = float64(x.Val)
		}
		f := Finalizacao(x.Tipo)
		if f == "Jump shot" || f == "Pull-up" || f == "Step back" {
			f += map[int32]string{2: " de 2", 3: " de 3"}[x.Val]
		}
		for _, c := range []k{{"finalizacao", f}, {"regiao", x.Zona}} {
			add(l, c, p)
			if x.Time == atk && s.entra(j, atk) {
				add(a, c, p)
				ta[c.g]++
			}
			if x.Time != def && (j.Casa == def || j.Fora == def) && s.entra(j, def) {
				add(d, c, p)
				td[c.g]++
			}
		}
	}
	pos, _ := t.Posses()
	nomeOrig := map[string]string{"OffMadeShot": "Após cesta sofrida", "OffMissedShot": "Após rebote defensivo", "OffDeadball": "Bola parada", "OffLiveBallTurnover": "Após roubo de bola", "OffTimeout": "Após pedido de tempo"}
	for i := range pos {
		p := &pos[i]
		j := t.JogoIdx[p.Jogo]
		if !p.Vale || !r.Visivel(j) {
			continue
		}
		n := nomeOrig[p.Orig]
		if n == "" {
			n = "Outra"
		}
		cs := []k{{"origem", n}}
		if p.Trans {
			cs = append(cs, k{"ritmo", "Transição"})
		} else {
			cs = append(cs, k{"ritmo", "Meia quadra"})
		}
		for _, c := range cs {
			add(l, c, float64(p.Pts))
			if p.Atk == atk && s.entra(j, atk) {
				add(a, c, float64(p.Pts))
				ta[c.g]++
			}
			if p.Def == def && s.entra(j, def) {
				add(d, c, float64(p.Pts))
				td[c.g]++
			}
		}
	}
	out := map[string][]LinhaPlano{}
	for c, x := range a {
		if x.T < 5 {
			continue
		}
		y := d[c]
		if y == nil {
			y = &Taxa{}
		}
		out[c.g] = append(out[c.g], LinhaPlano{c.n, Num(100 * x.T / ta[c.g]), Num(x.P()), int(x.T), Num(100 * Div(y.T, td[c.g])), Num(y.P()), int(y.T), Num(l[c].P()), Num(x.P() + y.P() - 2*l[c].P())})
	}
	for g := range out {
		sort.Slice(out[g], func(i, j int) bool {
			return out[g][i].N > out[g][j].N || out[g][i].N == out[g][j].N && out[g][i].Tipo < out[g][j].Tipo
		})
	}
	if v := t.planoJogadas(atk, def, r); v != nil {
		out["jogada"] = v
	}
	return out, nil
}

// ---------- Boletim ----------

type Boletim struct {
	Data      string           `json:"data"`
	Jogos     []base.Jogo      `json:"jogos"`
	Destaques []map[string]any `json:"destaques"`
	Triplos   []map[string]any `json:"triplos"`
	Maximas   []map[string]any `json:"maximas"`
	Estreias  []map[string]any `json:"estreias"`
	Lesoes    []Situacao       `json:"lesoes"`
	Trans     []base.Transacao `json:"transacoes"`
}

// BoletimDia usa apenas o que aconteceu até a data.
func (t *Temporada) BoletimDia(data string, time int64) *Boletim {
	b := &Boletim{Data: data, Jogos: []base.Jogo{}, Destaques: []map[string]any{}, Triplos: []map[string]any{}, Maximas: []map[string]any{}, Estreias: []map[string]any{}, Lesoes: []Situacao{}}
	for i := range t.Jogos {
		j := &t.Jogos[i]
		if j.Data != data || (time != 0 && j.Casa != time && j.Fora != time) {
			continue
		}
		b.Jogos = append(b.Jogos, *j)
		if !j.Final {
			continue
		}
		for _, a := range t.AtuJogo[j.ID] {
			if !a.Jogou() || (time != 0 && a.Time != time) {
				continue
			}
			var s Soma
			s.Add(a, false)
			it := map[string]any{"pid": a.PID, "nome": a.Nome, "time": a.Time, "jogo": a.Jogo, "a": a, "gs": Num(GameScore(&s))}
			b.Destaques = append(b.Destaques, it)
			if s.TD > 0 {
				b.Triplos = append(b.Triplos, it)
			}
			var ant int64
			mx, n := int32(-1), 0
			for _, o := range t.AtuPID[a.PID] {
				if o.Jogou() && t.JogoIdx[o.Jogo].Data < data {
					mx = max(mx, o.PTS)
					ant = o.Time
					n++
				}
			}
			if n >= 5 && a.PTS > mx && a.PTS >= 15 {
				b.Maximas = append(b.Maximas, map[string]any{"pid": a.PID, "nome": a.Nome, "time": a.Time, "jogo": a.Jogo, "pts": a.PTS, "antes": mx})
			}
			if n > 0 && ant != a.Time {
				b.Estreias = append(b.Estreias, map[string]any{"pid": a.PID, "nome": a.Nome, "de": ant, "para": a.Time, "jogo": a.Jogo})
			}
		}
	}
	sort.SliceStable(b.Destaques, func(x, y int) bool { return f64(b.Destaques[x]["gs"]) > f64(b.Destaques[y]["gs"]) })
	if len(b.Destaques) > 12 {
		b.Destaques = b.Destaques[:12]
	}
	b.Trans = []base.Transacao{}
	for _, x := range t.TransacoesAte(data, time, 0) {
		if x.Data == data {
			b.Trans = append(b.Trans, x)
		}
	}
	dur := t.ausencias(data)
	for _, l := range t.BoletimEm(data, "") {
		if (time == 0 || l.Time == time) && l.Status != "Available" {
			b.Lesoes = append(b.Lesoes, t.situacao(l, data, dur))
		}
	}
	sort.Slice(b.Lesoes, func(x, y int) bool {
		return b.Lesoes[x].Time < b.Lesoes[y].Time || b.Lesoes[x].Time == b.Lesoes[y].Time && b.Lesoes[x].Nome < b.Lesoes[y].Nome
	})
	return b
}

// Situacao é a última notícia de cada atleta até a data de referência.
type Situacao struct {
	base.Lesao
	Vencido bool   `json:"vencido"`
	Regiao  string `json:"regiao"`
	Voltou  string `json:"voltou"` // data da atuação posterior ao boletim
	Dias    int    `json:"dias"`   // fora desde o primeiro boletim do caso
	Tipico  any    `json:"tipico"` // mediana de dias fora nos casos parecidos, estimativa
	Acima   bool   `json:"acima"`  // menos da metade voltou: a mediana passa de Tipico
	N       int    `json:"nTipico"`
	Grupo   string `json:"grupo"`
}

func (t *Temporada) situacao(l base.Lesao, ref string, dur *ausencias) Situacao {
	s := Situacao{Lesao: l, Vencido: Dias(l.Data, ref) > 1, Regiao: regiaoLesao(l.Motivo)}
	for _, a := range t.AtuPID[l.PID] {
		if d := t.JogoIdx[a.Jogo].Data; a.Jogou() && d >= l.Data && d <= ref {
			s.Voltou = d
		}
	}
	c, tem := dur.atual[l.PID]
	if tem {
		s.Dias = Dias(c.ini, ref)
	}
	s.Tipico, s.Acima, s.N, s.Grupo = dur.parecidos(s.Regiao, max(c.grau, grauLesao(l.Motivo)))
	return s
}

func (t *Temporada) Situacoes(ref string) []Situacao {
	ult := map[int64]base.Lesao{}
	for _, l := range t.Les {
		if l.Data <= ref && (l.Em == "" || l.Em[:10] <= ref) && l.Data >= Somar(ref, -21) {
			ult[l.PID] = l
		}
	}
	dur := t.ausencias(ref)
	out := []Situacao{}
	for _, l := range ult {
		if l.Status == "Available" {
			continue
		}
		s := t.situacao(l, ref, dur)
		if s.Voltou != "" && l.Status != "Out" {
			continue
		}
		out = append(out, s)
	}
	sort.Slice(out, func(a, b int) bool {
		return out[a].Time < out[b].Time || out[a].Time == out[b].Time && out[a].Nome < out[b].Nome
	})
	return out
}

// A primeira região com algum dos termos vale: as mais específicas vêm antes.
var regioes = []struct{ nome, termos string }{
	{"Tornozelo", "ankle"},
	{"Joelho", "knee|acl|mcl|pcl|meniscus|patell|poplite|condyle"},
	{"Posterior da coxa", "hamstring"},
	{"Panturrilha", "calf|soleus|gastroc"},
	{"Costas", "back|lumbar|spin|sciatic|tailbone|tail bone|facet|l5|sacr|disc;|disc herni|coccyx|thoracic|trap"},
	{"Dedo do pé", "toe"},
	{"Pé", "foot|plantar|navicular|heel|metatars|midfoot|calcan|cuboid|lisfranc"},
	{"Ombro", "shoulder|ac joint|rotator|labrum|labral|acromio|clavicle|scapul"},
	{"Pescoço", "neck|cervical|whiplash"},
	{"Quadril", "hip|pelvi|iliac|ilium|femoral head|glute|si joint"},
	{"Virilha", "groin|pubalgia"},
	{"Adutor", "adductor"},
	{"Quadríceps", "quad"},
	{"Coxa", "thigh"},
	{"Punho", "wrist|scaphoid"},
	{"Dedo da mão", "finger|pinky"},
	{"Polegar", "thumb"},
	{"Mão", "hand|metacarp"},
	{"Cotovelo", "elbow|ucl|olecranon"},
	{"Braço", "arm;|forearm|bicep|tricep| arm |radius|ulna|humer"},
	{"Tendão de Aquiles", "achill"},
	{"Concussão", "concussion|head;|head contusion"},
	{"Doença", "illness|virus|flu|migraine|respiratory|pneumonia|gastro"},
	{"Costela", "rib"},
	{"Peito", "chest|lung|pneumotho|pector|stern"},
	{"Abdômen", "oblique|abdom|core;|core muscle|hernia|append"},
	{"Nariz", "nose|nasal"},
	{"Olho", "eye|orbital|cornea"},
	{"Rosto", "face|facial|jaw|dental|tooth|teeth|mouth|lip;"},
	{"Perna", "leg;|leg |fibula|tibia|tib/fib|shin|peroneal|perone"},
	{"G League", "g league"},
	{"Protocolo de saúde", "health and safety"},
	{"Recondicionamento", "recondition"},
	{"Troca pendente", "trade pending"},
	{"Decisão técnica", "coach's decision"},
	{"Inelegível", "ineligible"},
	{"Descanso", "rest"},
	{"Motivo pessoal", "personal"},
	{"Suspensão", "suspension"},
	{"Fora do time", "not with team"},
	{"Gestão de carga", "management"},
}

func regiaoLesao(m string) string {
	x := strings.ToLower(m)
	if i := strings.Index(x, "injury/illness"); i >= 0 {
		x = x[i+14:]
	}
	for _, r := range regioes {
		for _, k := range strings.Split(r.termos, "|") {
			if strings.Contains(x, k) {
				return r.nome
			}
		}
	}
	return ""
}

func virg(s string) string { return strings.ReplaceAll(s, ".", ",") }
