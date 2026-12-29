package motor

import (
	"errors"
	"math"
	"sync"

	"quadranba/internal/base"
)

type ResModelo struct {
	Nome    string `json:"nome"`
	Brier   any    `json:"brier"`
	LogLoss any    `json:"logloss"`
	Acerto  any    `json:"acerto"`
	MAE     any    `json:"mae"`
	N       int    `json:"n"`
}

type Faixa struct {
	De, Ate int
	N       int `json:"n"`
	Prev    any `json:"prev"`
	Real    any `json:"real"`
}

type Avaliacao struct {
	Treino    string      `json:"treino"`
	Validacao []ResModelo `json:"validacao"`
	Teste     []ResModelo `json:"teste"`
	Atual     []ResModelo `json:"atual"` // temporada em curso, só para acompanhar
	Ganho     *Ganho      `json:"ganho"`
	Escolhido string      `json:"escolhido"`
	Calib     []Faixa     `json:"calibracao"`
	Periodos  [4]string   `json:"periodos"`
	Nota      string      `json:"nota"`
}

// Ganho compara o log loss por jogo do modelo escolhido com o da referência
// simples nos jogos que não serviram para ajustar nem escolher.
type Ganho struct {
	Media any `json:"media"`
	De    any `json:"de"`
	Ate   any `json:"ate"`
	N     int `json:"n"`
}

func perdaLog(p, real float64) float64 {
	p = math.Max(.01, math.Min(.99, p))
	if real > 0 {
		return -math.Log(p)
	}
	return -math.Log(1 - p)
}

type acum struct{ b, l, a, m, n float64 }

func (x *acum) add(p, marg, real float64) {
	y := 0.
	if real > 0 {
		y = 1
	}
	p = math.Max(.01, math.Min(.99, p))
	x.b += (p - y) * (p - y)
	x.l -= y*math.Log(p) + (1-y)*math.Log(1-p)
	if (p > .5) == (y == 1) {
		x.a++
	}
	x.m += math.Abs(marg - real)
	x.n++
}

func (x *acum) somar(y acum) {
	x.b, x.l, x.a, x.m, x.n = x.b+y.b, x.l+y.l, x.a+y.a, x.m+y.m, x.n+y.n
}

func (x *acum) res(n string) ResModelo {
	return ResModelo{n, Num(Div(x.b, x.n)), Num(Div(x.l, x.n)), Num(100 * Div(x.a, x.n)), Num(Div(x.m, x.n)), int(x.n)}
}

// Avaliar percorre as temporadas em ordem. Cada jogo é previsto só com jogos de
// dias anteriores. A validação escolhe; o teste só mede.
func (a *Acervo) Avaliar(ate int) (*Avaliacao, error) {
	cands := []struct {
		nome    string
		mv, reg float64
	}{{"Ataque e defesa, meia-vida 30 dias", 30, 6}, {"Ataque e defesa, meia-vida 60 dias", 60, 6}, {"Ataque e defesa, meia-vida 120 dias", 120, 6}, {"Ataque e defesa, meia-vida 60 dias, mais encolhido", 60, 14}}
	const ref = "Referência simples: mando e campanha"
	const elenco, misto = "Atletas, equipe e boletim", "Média entre atletas e força da equipe"
	av := &Avaliacao{}
	av.Periodos = [4]string{base.NomeTemporada(ate - 4), base.NomeTemporada(ate-3) + " e " + base.NomeTemporada(ate-2), base.NomeTemporada(ate - 1), base.NomeTemporada(ate)}
	av.Treino = "Os pesos do modelo de atletas vêm de " + pesos.Treino + ". A temporada anterior inicia as forças das equipes. Nada foi ajustado com o teste nem com a temporada em curso."
	nm := len(cands) + 4
	val, tes, atu := make([]acum, nm), make([]acum, nm), make([]acum, nm)
	type pr struct{ p, y float64 }
	guard := make([][]pr, nm)
	type anual struct {
		ac    []acum
		guard [][]pr
	}
	umAno := func(ano int) (*anual, error) {
		t, err := a.Abrir(ano)
		if err != nil {
			return nil, err
		}
		p, err := a.Abrir(ano - 1)
		if err != nil {
			return nil, err
		}
		alvo, guard := make([]acum, nm), make([][]pr, nm)
		ant := p.terminados("")
		for i := range ant {
			ant[i].data = Somar(ant[i].data, 60)
		}
		js := t.terminados("")
		marg := []float64{}
		a.percorrer(t, func(_ *base.Jogo, x []float64) { marg = append(marg, margem(x)) })
		vit := map[int64]*Taxa{}
		elo := map[int64]float64{}
		for _, j := range ant {
			atualizarElo(elo, j)
		}
		for k := range elo {
			elo[k] *= .75
		}
		fs := make([]*Forca, len(cands))
		dia := ""
		var pend []jg
		for i, j := range js {
			if j.data != dia {
				for _, x := range pend {
					atualizarElo(elo, x)
					v := vit[x.casa]
					w := vit[x.fora]
					v.T++
					w.T++
					if x.pc > x.pf {
						v.C++
					} else {
						w.C++
					}
				}
				pend = nil
				if dia == "" || Dias(dia, j.data) >= 1 && i%3 == 0 || fs[0] == nil {
					h := append(append([]jg{}, ant...), js[:i]...)
					for c := range cands {
						fs[c] = ajustar(h, j.data, cands[c].mv, cands[c].reg)
					}
				}
				dia = j.data
			}
			for _, x := range []int64{j.casa, j.fora} {
				if vit[x] == nil {
					vit[x] = &Taxa{}
				}
			}
			real := j.pc - j.pf
			usar := func(k int, p, m float64) {
				alvo[k].add(p, m, real)
				if ano >= ate-1 {
					y := 0.
					if real > 0 {
						y = 1
					}
					guard[k] = append(guard[k], pr{p, y})
				}
			}
			for c := range cands {
				x, y := fs[c].Placar(j.casa, j.fora)
				usar(c, phi((x-y)/13), x-y)
			}
			x, y := fs[1].Placar(j.casa, j.fora)
			usar(len(cands)+2, phi(marg[i]/pesos.Sigma), marg[i])
			mm := (marg[i] + x - y) / 2
			usar(len(cands)+3, phi(mm/pesos.Sigma), mm)
			e := elo[j.casa] - elo[j.fora] + 60
			usar(len(cands), 1/(1+math.Pow(10, -e/400)), e/28)
			pa, pb := (vit[j.casa].C+5)/(vit[j.casa].T+10), (vit[j.fora].C+5)/(vit[j.fora].T+10)
			l := math.Log(pa/(1-pa)) - math.Log(pb/(1-pb)) + .25
			usar(len(cands)+1, 1/(1+math.Exp(-l)), l*7)
			pend = append(pend, j)
		}
		return &anual{alvo, guard}, nil
	}
	// As temporadas não dependem umas das outras e rodam ao mesmo tempo.
	var res [4]*anual
	var erros [4]error
	var wg sync.WaitGroup
	for i := range res {
		wg.Go(func() { res[i], erros[i] = umAno(ate - 3 + i) })
	}
	wg.Wait()
	if err := errors.Join(erros[:]...); err != nil {
		return nil, err
	}
	for i, alvo := range [][]acum{val, val, tes, atu} {
		for k := range alvo {
			alvo[k].somar(res[i].ac[k])
			guard[k] = append(guard[k], res[i].guard[k]...)
		}
	}
	nomes := []string{}
	for _, c := range cands {
		nomes = append(nomes, c.nome)
	}
	nomes = append(nomes, "Elo com margem", ref, elenco, misto)
	r := len(cands) + 1
	m := r
	for i, n := range nomes {
		av.Validacao = append(av.Validacao, val[i].res(n))
		av.Teste = append(av.Teste, tes[i].res(n))
		if atu[i].n > 0 {
			av.Atual = append(av.Atual, atu[i].res(n))
		}
		if val[i].l/val[i].n < val[m].l/val[m].n {
			m = i
		}
	}
	av.Escolhido = nomes[m]
	s, s2, n := 0., 0., float64(len(guard[m]))
	for i, x := range guard[m] {
		d := perdaLog(guard[r][i].p, x.y) - perdaLog(x.p, x.y)
		s += d
		s2 += d * d
	}
	if n > 1 {
		med, ep := s/n, math.Sqrt((s2/n-s/n*s/n)/n)
		av.Ganho = &Ganho{Num(med), Num(med - 1.96*ep), Num(med + 1.96*ep), int(n)}
	}
	av.Nota = "Escolha pelo menor log loss na validação. Se nenhum candidato supera a referência simples, ela é mantida."
	for d := 0; d < 100; d += 10 {
		f := Faixa{De: d, Ate: d + 10}
		s, y := 0., 0.
		for _, x := range guard[m] {
			if x.p*100 >= float64(d) && x.p*100 < float64(d+10) {
				f.N++
				s += x.p
				y += x.y
			}
		}
		f.Prev, f.Real = Num(100*Div(s, float64(f.N))), Num(100*Div(y, float64(f.N)))
		av.Calib = append(av.Calib, f)
	}
	return av, nil
}

func atualizarElo(e map[int64]float64, j jg) {
	d := e[j.casa] - e[j.fora] + 60
	p := 1 / (1 + math.Pow(10, -d/400))
	y := 0.
	if j.pc > j.pf {
		y = 1
	}
	m := math.Pow(math.Abs(j.pc-j.pf)+3, .8) / (7.5 + .006*math.Abs(d))
	k := 20 * m * (y - p)
	e[j.casa] += k
	e[j.fora] -= k
}
