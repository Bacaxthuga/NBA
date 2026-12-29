package motor

import (
	"math"
	"slices"
	"sort"

	"quadranba/internal/base"
)

// Modelo de elenco: a diferença esperada de um jogo é uma soma ponderada da
// força recente das equipes, do descanso e do que cada atleta disponível produz
// por minuto. Tudo vem de jogos anteriores e do último boletim antes do início.
// Os pesos ficam em pesos.go e são gerados por tools/pesos.py.

const nProd = 12 // pontos, erros de quadra, 3PM, LL perdidos, RO, RD, AST, ROU, TOC, ERR, faltas, saldo

type produz [nProd]float64

type fichaJog struct {
	m, min float64 // minutos com peso recente; minutos esperados quando joga
	s      produz
	time   int64
	n      int
}

type fichaTime struct {
	atk, def, va, vd float64
	dias             []string
	fora             map[int64]int // jogos da equipe desde a última atuação de cada atleta
}

type mundo struct {
	j       map[int64]*fichaJog
	e       map[int64]*fichaTime
	liga    produz
	pts     float64
	parcial bool // sem a temporada anterior instalada
}

func novoMundo() *mundo {
	return &mundo{j: map[int64]*fichaJog{}, e: map[int64]*fichaTime{}, pts: 105,
		liga: produz{.42, .45, .04, .05, .045, .13, .09, .033, .02, .06, .09, 0}}
}

func (m *mundo) copia() *mundo {
	c := *m
	c.j, c.e = make(map[int64]*fichaJog, len(m.j)), make(map[int64]*fichaTime, len(m.e))
	for k, v := range m.j {
		x := *v
		c.j[k] = &x
	}
	for k, v := range m.e {
		x := *v
		x.dias = append([]string(nil), v.dias...)
		x.fora = make(map[int64]int, len(v.fora))
		for p, n := range v.fora {
			x.fora[p] = n
		}
		c.e[k] = &x
	}
	return &c
}

func (m *mundo) time(id int64) *fichaTime {
	if m.e[id] == nil {
		m.e[id] = &fichaTime{va: 30, vd: 30, fora: map[int64]int{}}
	}
	return m.e[id]
}

// virada aproxima as equipes da média entre temporadas.
func (m *mundo) virada() {
	for _, e := range m.e {
		e.atk, e.def, e.va, e.vd, e.dias = e.atk*.7, e.def*.7, e.va+12, e.vd+12, nil
		for p := range e.fora {
			e.fora[p] = 0
		}
	}
}

const mandoBase = 2.8

func (m *mundo) aplicar(t *Temporada, j *base.Jogo) {
	as := t.AtuJogo[j.ID]
	c, f := m.time(j.Casa), m.time(j.Fora)
	for _, e := range []*fichaTime{c, f} {
		for p := range e.fora {
			e.fora[p]++
		}
		e.dias = append(e.dias, j.Data)
	}
	var soma produz
	mins := 0.
	for _, a := range as {
		if a.Seg <= 0 {
			continue
		}
		x, mi := a, float64(a.Seg)/60
		v := produz{float64(x.PTS), float64(x.FGA - x.FGM), float64(x.FG3M), float64(x.FTA - x.FTM), float64(x.ORB), float64(x.DRB),
			float64(x.AST), float64(x.STL), float64(x.BLK), float64(x.TOV), float64(x.PF), float64(x.PM)}
		p := m.j[a.PID]
		if p == nil {
			p = &fichaJog{min: mi}
			m.j[a.PID] = p
		}
		p.m = p.m*.985 + mi
		for k := range v {
			p.s[k] = p.s[k]*.985 + v[k]
			soma[k] += v[k]
		}
		if p.n >= 4 {
			p.min = .8*p.min + .2*mi
		} else {
			p.min = (p.min*float64(p.n) + mi) / float64(p.n+1)
		}
		p.n++
		p.time = a.Time
		m.time(a.Time).fora[a.PID] = 0
		mins += mi
	}
	if mins > 0 {
		for k := 0; k < nProd-1; k++ {
			m.liga[k] += .002 * (soma[k]/mins - m.liga[k])
		}
	}
	reg := 48 / (48 + 5*float64(j.Pror))
	pc, pf := float64(j.PC)*reg, float64(j.PF)*reg
	filtro := func(o, d *fichaTime, y float64) {
		v := o.va + d.vd + 125
		er := y - o.atk - d.def
		k1, k2 := o.va/v, d.vd/v
		o.atk += k1 * er
		d.def += k2 * er
		o.va *= 1 - k1
		d.vd *= 1 - k2
	}
	filtro(c, f, pc-m.pts-mandoBase/2)
	filtro(f, c, pf-m.pts+mandoBase/2)
	for _, e := range []*fichaTime{c, f} {
		e.va += .12
		e.vd += .12
	}
	m.pts += .004 * ((pc+pf)/2 - m.pts)
}

// chanceModelo é a participação suposta para cada situação do boletim.
var chanceModelo = map[string]float64{"Out": 0, "Doubtful": .08, "Questionable": .5, "Probable": .88, "Available": .97}

// elenco soma a produção esperada da equipe, com 240 minutos repartidos entre
// até 11 atletas. pleno ignora o boletim e as simulações.
func (m *mundo) elenco(time int64, bol map[int64]base.Lesao, pres map[int64]presumida, forcar map[int64]int, pleno bool) produz {
	var r produz
	e := m.time(time)
	tem := false
	for _, l := range bol {
		tem = tem || l.Time == time
	}
	type it struct {
		pid int64
		p   *fichaJog
		min float64
	}
	var v []it
	for pid, g := range e.fora {
		p := m.j[pid]
		w, posto := forcar[pid]
		if p == nil || p.time != time || g > 25 && !posto {
			continue
		}
		c := 1.
		l, listado := bol[pid]
		s, suposto := pres[pid]
		switch {
		case pleno && (listado || posto || suposto):
		case posto:
			c = float64(w)
		case listado:
			c = chanceModelo[l.Status]
		case suposto && g > 0:
			c = s.chance
		case tem && g > 0:
			c = .9
			if g > 2 {
				c = .35
			}
		case !tem && g > 0:
			c = .75
			if g > 9 {
				c = .03
			} else if g > 3 {
				c = .15
			} else if g > 1 {
				c = .5
			}
		}
		v = append(v, it{pid, p, p.min * c})
	}
	if len(v) < 5 {
		return r
	}
	sort.Slice(v, func(a, b int) bool {
		if v[a].min != v[b].min {
			return v[a].min > v[b].min
		}
		return v[a].pid < v[b].pid
	})
	v = v[:min(11, len(v))]
	for i := 0; i < 15; i++ {
		s := 0.
		for _, x := range v {
			s += x.min
		}
		for k := range v {
			v[k].min = math.Min(40, v[k].min*240/math.Max(s, 1))
		}
	}
	for _, x := range v {
		q := m.taxa(x.p)
		for k := range r {
			r[k] += x.min * q[k]
		}
	}
	return r
}

// taxa é a produção por minuto acima da média da liga, encolhida para um nível
// um pouco abaixo da média quando há poucos minutos.
func (m *mundo) taxa(p *fichaJog) produz {
	fator := produz{.9, 1, .9, 1, 1, 1, .9, .95, 1, 1, 1.1, 1}
	var r produz
	for k := range r {
		r[k] = (p.s[k]+400*m.liga[k]*fator[k])/(p.m+400) - m.liga[k]
	}
	return r
}

// Valor converte a produção do atleta em pontos de saldo por 48 minutos em
// relação a um atleta médio, com os pesos do modelo.
func (m *mundo) Valor(pid int64) (float64, bool) {
	p := m.j[pid]
	if p == nil {
		return 0, false
	}
	s := 0.
	for k, x := range m.taxa(p) {
		s += 48 * x * pesos.X[nCtx+k]
	}
	return s, true
}

const nCtx = 7

// NomesAtrib nomeia as colunas na ordem dos pesos.
var NomesAtrib = []string{"forca", "seguidoCasa", "seguidoFora", "em4", "em7", "altitude", "descanso",
	"pts", "errou", "fg3m", "llperdido", "orb", "drb", "ast", "stl", "blk", "tov", "pf", "pm"}

// marcados lista os jogos da equipe já no calendário entre lim e a data, ainda
// sem resultado conhecido: contam para o cansaço, não para a força.
func (t *Temporada) marcados(time int64, lim, data string) []string {
	var v []string
	for i := range t.Jogos {
		if j := &t.Jogos[i]; j.Data < data && (j.Data >= lim || !j.Final) && (j.Casa == time || j.Fora == time) {
			v = append(v, j.Data)
		}
	}
	return v
}

func (e *fichaTime) desc(data string, marcados []string) (dias, em4, em7 float64) {
	dias = 7
	v := e.dias
	if len(marcados) > 0 {
		v = append(slices.Clone(v[max(0, len(v)-8):]), marcados...)
		slices.Sort(v)
	}
	if n := len(v); n > 0 {
		dias = math.Min(7, float64(Dias(v[n-1], data)))
		for i := n - 1; i >= 0 && i >= n-5; i-- {
			d := Dias(v[i], data)
			if d <= 4 && i >= n-4 {
				em4++
			}
			if d <= 7 {
				em7++
			}
		}
	}
	return
}

func (m *mundo) atributos(j *base.Jogo, ec, ef produz) []float64 {
	return m.atributosCom(j, ec, ef, nil, nil)
}

func (m *mundo) atributosCom(j *base.Jogo, ec, ef produz, mc, mf []string) []float64 {
	c, f := m.time(j.Casa), m.time(j.Fora)
	dc, c4, c7 := c.desc(j.Data, mc)
	df, f4, f7 := f.desc(j.Data, mf)
	um := func(b bool) float64 {
		if b {
			return 1
		}
		return 0
	}
	x := []float64{c.atk + f.def - f.atk - c.def, um(dc == 1), um(df == 1), c4 - f4, c7 - f7,
		um(j.Casa == 1610612743 || j.Casa == 1610612762), math.Min(dc, 4) - math.Min(df, 4)}
	for k := range ec {
		x = append(x, ec[k]-ef[k])
	}
	return x
}

func margem(x []float64) float64 {
	s := pesos.Mando
	for i, v := range x {
		s += v * pesos.X[i]
	}
	return s
}

// mundoInicio reproduz as duas temporadas anteriores que estiverem instaladas.
func (a *Acervo) mundoInicio(t *Temporada) *mundo {
	return memo(t, "mundo", func() *mundo {
		m := novoMundo()
		for ano := t.Ano - 2; ano < t.Ano; ano++ {
			p, err := a.Abrir(ano)
			if err != nil {
				m.parcial = true
				continue
			}
			m.virada()
			for i := range p.Jogos {
				if p.Jogos[i].Final {
					m.aplicar(p, &p.Jogos[i])
				}
			}
		}
		m.virada()
		return m
	})
}

func (a *Acervo) mundoEm(t *Temporada, antesDe string) *mundo {
	return memo(t, "mundo"+antesDe, func() *mundo {
		m := a.mundoInicio(t).copia()
		for i := range t.Jogos {
			if j := &t.Jogos[i]; j.Final && j.Data < antesDe {
				m.aplicar(t, j)
			}
		}
		return m
	})
}

// percorrer entrega os atributos de cada jogo terminado, sem usar o próprio dia.
func (a *Acervo) percorrer(t *Temporada, fn func(j *base.Jogo, x []float64)) {
	m := a.mundoInicio(t).copia()
	k := 0
	for i := range t.Jogos {
		j := &t.Jogos[i]
		if !j.Final {
			continue
		}
		for ; t.Jogos[k].Data < j.Data; k++ {
			if t.Jogos[k].Final {
				m.aplicar(t, &t.Jogos[k])
			}
		}
		b := t.BoletimEm(j.Data, InicioLeste(j))
		fn(j, m.atributos(j, m.elenco(j.Casa, b, nil, nil, false), m.elenco(j.Fora, b, nil, nil, false)))
	}
}

// Atributos lista as entradas do modelo para o ajuste dos pesos fora do aplicativo.
func (a *Acervo) Atributos(de, ate int, fn func(ano int, id string, dif int, x []float64)) error {
	for ano := de; ano <= ate; ano++ {
		t, err := a.Abrir(ano)
		if err != nil {
			return err
		}
		a.percorrer(t, func(j *base.Jogo, x []float64) { fn(ano, j.ID, int(j.PC)-int(j.PF), x) })
	}
	return nil
}
