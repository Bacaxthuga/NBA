package motor

import (
	"cmp"
	"slices"
	"sort"

	"quadranba/internal/base"
)

type Grupo struct {
	PIDs   []int64  `json:"pids"`
	Nomes  []string `json:"nomes"`
	Time   int64    `json:"time"`
	Jogos  int      `json:"jogos"`
	Min    any      `json:"min"`
	Posses int      `json:"posses"`
	Saldo  int      `json:"saldo"`
	ORtg   any      `json:"ortg"`
	DRtg   any      `json:"drtg"`
	Net    any      `json:"net"`
	Estim  any      `json:"estimada"` // % das posses de jogos cujos minutos não fecham com o box score
}

type grupoAc struct {
	q     Quadra
	jogos map[string]bool
	est   float64
}

func combinar(v [5]int64, k int, f func([5]int64)) {
	sort.Slice(v[:], func(a, b int) bool { return v[a] < v[b] })
	var c [5]int64
	var rec func(i, n int)
	rec = func(i, n int) {
		if n == k {
			f(c)
			return
		}
		for ; i <= 5-(k-n); i++ {
			c[n] = v[i]
			rec(i+1, n+1)
		}
		c[n] = 0
	}
	rec(0, 0)
}

// Formacoes agrega duplas a quintetos. Com fechamento, usa só os 5 minutos
// finais do 4º período e as prorrogações, com diferença de até 10 pontos.
func (t *Temporada) Formacoes(time int64, tam int, r Recorte, minPosses int, com int64, fechamento bool) ([]Grupo, error) {
	pos, err := t.Posses()
	if err != nil {
		return nil, err
	}
	if tam < 2 || tam > 5 {
		tam = 5
	}
	s := t.selecionar(r)
	m := map[[5]int64]*grupoAc{}
	marg := map[string]int32{} // vantagem do mandante ao longo do jogo
	for i := range pos {
		p := &pos[i]
		j := t.JogoIdx[p.Jogo]
		mg := marg[p.Jogo]
		if p.Atk == j.Casa {
			marg[p.Jogo] += p.Pts
		} else {
			marg[p.Jogo] -= p.Pts
		}
		if p.Atk != time && p.Def != time || !s.entra(j, time) {
			continue
		}
		if fechamento && (p.Per < 4 || p.Ini > 300 || mg > 10 || mg < -10) {
			continue
		}
		q := p.Ataque()
		if p.Def == time {
			q = p.Defesa()
		}
		if tem(q, 0) || (com != 0 && !tem(q, com)) {
			continue
		}
		combinar(q, tam, func(c [5]int64) {
			if com != 0 && !tem(c, com) {
				return
			}
			g := m[c]
			if g == nil {
				g = &grupoAc{jogos: map[string]bool{}}
				m[c] = g
			}
			g.q.add(p, p.Atk == time)
			g.jogos[p.Jogo] = true
			if !quintetoConfiavel(p) && p.Vale {
				g.est++
			}
		})
	}
	out := []Grupo{}
	for c, g := range m {
		if n := int(g.q.PA + g.q.PD); n >= minPosses {
			x := Grupo{Time: time, Jogos: len(g.jogos), Min: Num(g.q.Seg / 60), Posses: n, Saldo: int(g.q.PTA - g.q.PTD),
				ORtg: Num(g.q.ORtg()), DRtg: Num(g.q.DRtg()), Net: Num(g.q.Net()), Estim: Num(100 * Div(g.est, float64(n)))}
			for _, p := range c[:tam] {
				x.PIDs = append(x.PIDs, p)
				x.Nomes = append(x.Nomes, t.NomeDe(p))
			}
			out = append(out, x)
		}
	}
	slices.SortFunc(out, func(a, b Grupo) int { // o desempate mantém a mesma ordem, e o mesmo corte, a cada consulta
		return cmp.Or(cmp.Compare(b.Posses, a.Posses), cmp.Compare(f64(b.Min), f64(a.Min)), cmp.Compare(a.Time, b.Time), slices.Compare(a.PIDs, b.PIDs))
	})
	if len(out) > 400 {
		out = out[:400]
	}
	return out, nil
}

func (t *Temporada) NomeDe(pid int64) string {
	if a := t.AtuPID[pid]; len(a) > 0 {
		return a[0].Nome
	}
	if c := t.Cad[pid]; c != nil {
		return c.Nome
	}
	return "Não identificado"
}

type ComSem struct {
	Caso   string `json:"caso"`
	Posses int    `json:"posses"`
	Min    any    `json:"min"`
	Saldo  int    `json:"saldo"`
	ORtg   any    `json:"ortg"`
	DRtg   any    `json:"drtg"`
	Net    any    `json:"net"`
}

// QuatroCasos separa as posses da equipe em A e B juntos, só A, só B e nenhum,
// nos jogos em que os dois estiveram disponíveis e atuaram por ela.
func (t *Temporada) QuatroCasos(time, a, b int64, r Recorte) ([]ComSem, int, error) {
	pos, err := t.Posses()
	if err != nil {
		return nil, 0, err
	}
	s := t.selecionar(r)
	jog := map[string]int{}
	for _, p := range []int64{a, b} {
		for _, x := range t.AtuPID[p] {
			if x.Time == time && x.Jogou() && s.entra(t.JogoIdx[x.Jogo], time) {
				jog[x.Jogo]++
			}
		}
	}
	n := 0
	for _, c := range jog {
		if c == 2 {
			n++
		}
	}
	var q [4]Quadra
	for i := range pos {
		p := &pos[i]
		if jog[p.Jogo] != 2 || (p.Atk != time && p.Def != time) {
			continue
		}
		v := p.Ataque()
		if p.Def == time {
			v = p.Defesa()
		}
		k := 3
		switch ta, tb := tem(v, a), tem(v, b); {
		case ta && tb:
			k = 0
		case ta:
			k = 1
		case tb:
			k = 2
		}
		q[k].add(p, p.Atk == time)
	}
	na, nb := t.NomeDe(a), t.NomeDe(b)
	out := make([]ComSem, 4)
	for i, c := range []string{na + " e " + nb, "Só " + na, "Só " + nb, "Nenhum dos dois"} {
		out[i] = ComSem{c, int(q[i].PA + q[i].PD), Num(q[i].Seg / 60), int(q[i].PTA - q[i].PTD), Num(q[i].ORtg()), Num(q[i].DRtg()), Num(q[i].Net())}
	}
	return out, n, nil
}

// Trecho contínuo com os mesmos dez jogadores.
type Trecho struct {
	Per    int32   `json:"per"`
	Ini    int32   `json:"ini"`
	Fim    int32   `json:"fim"`
	Casa   []int64 `json:"casa"`
	Fora   []int64 `json:"fora"`
	PC     int32   `json:"pc"`
	PF     int32   `json:"pf"`
	Posses int     `json:"posses"`
	Certo  bool    `json:"certo"`
}

func (t *Temporada) Trechos(id string) []Trecho {
	j := t.JogoIdx[id]
	var out []Trecho
	var ult [2][5]int64
	for _, p := range t.PossesDoJogo(id) {
		c, f := p.Ataque(), p.Defesa()
		if p.Atk != j.Casa {
			c, f = f, c
		}
		sort.Slice(c[:], func(a, b int) bool { return c[a] < c[b] })
		sort.Slice(f[:], func(a, b int) bool { return f[a] < f[b] })
		k := [2][5]int64{c, f}
		if len(out) == 0 || out[len(out)-1].Per != p.Per || ult != k {
			cc, ff := c, f
			out = append(out, Trecho{Per: p.Per, Ini: p.Ini, Fim: p.Fim, Casa: cc[:], Fora: ff[:], Certo: true})
			ult = k
		}
		x := &out[len(out)-1]
		x.Fim = p.Fim
		if p.Atk == j.Casa {
			x.PC += p.Pts
		} else {
			x.PF += p.Pts
		}
		if p.Vale {
			x.Posses++
		}
		if !quintetoConfiavel(p) || tem(c, 0) || tem(f, 0) {
			x.Certo = false
		}
	}
	return out
}

// quintetoConfiavel aceita a rotação oficial e o quinteto reconstruído cujos
// minutos fecham com o box score.
func quintetoConfiavel(p *base.Posse) bool {
	return p.Font == base.FontRotacao || p.Font == base.FontConferida || p.Font == base.FontCorrigida
}
