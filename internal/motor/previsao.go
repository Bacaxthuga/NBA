package motor

import (
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
	"time"
	_ "time/tzdata"

	"quadranba/internal/base"
)

const VersaoModelo = "elenco 2.1"

// Forca guarda ataque e defesa em pontos por jogo acima da média, estimados
// só com jogos anteriores ao corte.
type Forca struct {
	Media, Mando float64
	Atk, Def     map[int64]float64
	N            map[int64]int
	Sigma        float64
}

type jg struct {
	casa, fora int64
	pc, pf     float64
	data       string
}

func (t *Temporada) terminados(antesDe string) []jg {
	var v []jg
	for i := range t.Jogos {
		j := &t.Jogos[i]
		if j.Final && (antesDe == "" || j.Data < antesDe) {
			v = append(v, jg{j.Casa, j.Fora, float64(j.PC), float64(j.PF), j.Data})
		}
	}
	return v
}

// ajustar resolve por iterações um modelo de pontos: média ± mando/2 + ataque
// − defesa adversária, com peso menor para jogos antigos e encolhimento para
// zero (reg jogos equivalentes) quando há pouca amostra.
func ajustar(js []jg, ref string, meiaVida, reg float64) *Forca {
	f := &Forca{Media: 112, Mando: 2.2, Atk: map[int64]float64{}, Def: map[int64]float64{}, N: map[int64]int{}, Sigma: 13}
	if len(js) == 0 {
		return f
	}
	w := make([]float64, len(js))
	sw, sp, sm := 0., 0., 0.
	for i, j := range js {
		w[i] = math.Pow(.5, float64(Dias(j.data, ref))/meiaVida)
		sw += w[i]
		sp += w[i] * (j.pc + j.pf) / 2
		sm += w[i] * (j.pc - j.pf)
		f.N[j.casa]++
		f.N[j.fora]++
	}
	f.Media = sp / sw
	f.Mando = (sm + 2.2*40) / (sw + 40)
	// Índices densos no lugar de mapas: a conta é a mesma, várias vezes mais rápida.
	ix := map[int64]int{}
	var ids []int64
	idx := func(id int64) int {
		k, ok := ix[id]
		if !ok {
			k = len(ids)
			ix[id] = k
			ids = append(ids, id)
		}
		return k
	}
	type par struct{ c, f int }
	ps := make([]par, len(js))
	for i, j := range js {
		ps[i] = par{idx(j.casa), idx(j.fora)}
	}
	n := len(ids)
	atk, def, d := make([]float64, n), make([]float64, n), make([]float64, n)
	for i, p := range ps {
		d[p.c] += w[i]
		d[p.f] += w[i]
	}
	na, nd := make([]float64, n), make([]float64, n)
	h := f.Mando / 2
	for it := 0; it < 25; it++ {
		clear(na)
		clear(nd)
		for i, j := range js {
			c, v := ps[i].c, ps[i].f
			na[c] += w[i] * (j.pc - f.Media - h + def[v])
			nd[v] -= w[i] * (j.pc - f.Media - h - atk[c])
			na[v] += w[i] * (j.pf - f.Media + h + def[c])
			nd[c] -= w[i] * (j.pf - f.Media + h - atk[v])
		}
		for k := range d {
			atk[k] = .5*atk[k] + .5*na[k]/(d[k]+reg)
			def[k] = .5*def[k] + .5*nd[k]/(d[k]+reg)
		}
	}
	for k, id := range ids {
		f.Atk[id], f.Def[id] = atk[k], def[k]
	}
	return f
}

// ForcaEm estima as equipes com os jogos anteriores à data e os finais da
// temporada passada, se instalada, como ponto de partida.
func (a *Acervo) ForcaEm(t *Temporada, antesDe string) *Forca {
	return memo(t, "forca"+antesDe, func() *Forca {
		js := t.terminados(antesDe)
		if p, err := a.Abrir(t.Ano - 1); err == nil {
			ant := p.terminados("")
			for i := range ant { // aproxima a temporada passada do início da atual
				ant[i].data = Somar(ant[i].data, 60)
			}
			js = append(ant, js...)
		}
		return ajustar(js, antesDe, 60, 6)
	})
}

func (f *Forca) Placar(casa, fora int64) (float64, float64) {
	return f.Media + f.Mando/2 + f.Atk[casa] - f.Def[fora], f.Media - f.Mando/2 + f.Atk[fora] - f.Def[casa]
}

type ProjJogador struct {
	PID     int64          `json:"pid"`
	Nome    string         `json:"nome"`
	Status  string         `json:"status"`
	Titular bool           `json:"titular"`
	Chance  any            `json:"chance"`
	Min     any            `json:"min"`
	Media   map[string]any `json:"media"`
	P10     map[string]any `json:"p10"`
	P90     map[string]any `json:"p90"`
	DD      any            `json:"dd"`
	TD      any            `json:"td"`
	Amostra int            `json:"amostra"`
	Valor   any            `json:"valor"` // saldo por 48 min acima de um atleta médio, segundo o modelo
}

type Previsao struct {
	Jogo      base.Jogo     `json:"jogo"`
	Corte     string        `json:"corte"` // só dados anteriores a esta data
	Modelo    string        `json:"modelo"`
	Chance    any           `json:"chanceCasa"`
	PtsCasa   any           `json:"ptsCasa"`
	PtsFora   any           `json:"ptsFora"`
	Casa      []ProjJogador `json:"casa"`
	Fora      []ProjJogador `json:"fora"`
	AjCasa    any           `json:"ajusteCasa"`
	AjFora    any           `json:"ajusteFora"`
	Descanso  [2]int        `json:"descanso"`
	Boletim   string        `json:"boletim"`
	Avisos    []string      `json:"avisos"`
	Semente   uint64        `json:"semente"`
	Amostras  int           `json:"reamostragens"`
	Titulares string        `json:"titulares"`
}

var ordemStatus = map[string]float64{"Out": 0, "Doubtful": .1, "Questionable": .5, "Probable": .85, "Available": .97}

// ChancePorStatus mede, em jogos anteriores à data, quantas vezes cada
// situação do último boletim terminou em participação.
func (t *Temporada) ChancePorStatus(antesDe string) map[string]float64 {
	return memo(t, "chstatus"+antesDe, func() map[string]float64 {
		ult := map[string]base.Lesao{}
		for _, l := range t.Les {
			if l.Data < antesDe && t.JogoIdx[l.Jogo] != nil && t.JogoIdx[l.Jogo].Final {
				ult[l.Jogo+fmt.Sprint(l.PID)] = l
			}
		}
		x := map[string]Taxa{}
		for _, l := range ult {
			c := x[l.Status]
			c.T++
			for _, a := range t.AtuJogo[l.Jogo] {
				if a.PID == l.PID && a.Jogou() {
					c.C++
				}
			}
			x[l.Status] = c
		}
		r := map[string]float64{}
		for s, p := range ordemStatus {
			r[s] = (x[s].C + 20*p) / (x[s].T + 20)
		}
		return r
	})
}

// BoletimEm devolve a última situação publicada para a data do jogo. O horário
// limite evita usar boletins posteriores ao início.
func (t *Temporada) BoletimEm(data, ate string) map[int64]base.Lesao {
	r := map[int64]base.Lesao{}
	for _, l := range t.Les {
		if l.Data == data && (ate == "" || l.Em <= ate) {
			r[l.PID] = l
		}
	}
	return r
}

func (t *Temporada) ultimoTime(pid int64, antesDe string) (int64, int) {
	as := t.AtuPID[pid]
	for i := len(as) - 1; i >= 0; i-- {
		if t.JogoIdx[as[i].Jogo].Data < antesDe {
			return as[i].Time, i
		}
	}
	return 0, -1
}

// VinculoEm devolve a equipe do atleta na data: a última por que atuou até o corte,
// a de estreia se ainda não atuou, ou a do elenco publicado se não há atuação.
func (t *Temporada) VinculoEm(pid int64, corte string) int64 {
	if corte == "" {
		corte = "9999-01-01"
	} else {
		corte = Somar(corte, 1)
	}
	if tm, k := t.ultimoTime(pid, corte); k >= 0 {
		return tm
	}
	if as := t.AtuPID[pid]; len(as) > 0 {
		return as[0].Time
	}
	if c := t.Cad[pid]; c != nil {
		return c.Time
	}
	return 0
}

const Reamostragens = 2000

// Prever projeta um jogo com informações anteriores à data dele. forcar troca a
// situação de atletas: 0 = fora, 1 = joga.
func (a *Acervo) Prever(t *Temporada, id string, forcar map[int64]int) (*Previsao, error) {
	return a.PreverCom(t, id, forcar, "")
}

// limite é a primeira data fora do alcance da previsão: o dia do jogo ou, se a
// pessoa escolheu um corte anterior, o dia seguinte ao corte.
func limite(j *base.Jogo, corte string) string {
	if corte != "" && corte < j.Data {
		return Somar(corte, 1)
	}
	return j.Data
}

// boletimPara só usa o boletim do dia do jogo quando o corte permite vê-lo.
func (t *Temporada) boletimPara(j *base.Jogo, corte string) map[int64]base.Lesao {
	if corte != "" && corte < j.Data {
		return map[int64]base.Lesao{}
	}
	return t.BoletimEm(j.Data, InicioLeste(j))
}

// PreverCom é Prever respeitando a data de corte escolhida.
func (a *Acervo) PreverCom(t *Temporada, id string, forcar map[int64]int, corte string) (*Previsao, error) {
	j := t.JogoIdx[id]
	if j == nil {
		return nil, fmt.Errorf("jogo não encontrado")
	}
	lim := limite(j, corte)
	f := a.ForcaEm(t, lim)
	p := &Previsao{Jogo: *j, Corte: lim, Modelo: VersaoModelo, Amostras: Reamostragens, Avisos: []string{}, Titulares: "estimados pelos jogos recentes"}
	p.Semente = semente(id)
	bol := t.boletimPara(j, corte)
	prc, prf := t.presumir(j.Casa, j, lim, bol), t.presumir(j.Fora, j, lim, bol)
	const presume = " A chance de cada atleta vem do último boletim da equipe e dos jogos recentes."
	if corte != "" && corte < j.Data {
		x := "A data de corte é anterior ao dia do jogo. O boletim de lesões dele não foi usado."
		if prc != nil || prf != nil {
			x += presume
		}
		p.Avisos = append(p.Avisos, x)
	} else if prc != nil && prf != nil {
		p.Avisos = append(p.Avisos, "O boletim deste jogo ainda não saiu."+presume)
	} else if prc != nil || prf != nil {
		x := j.Casa
		if prf != nil {
			x = j.Fora
		}
		p.Avisos = append(p.Avisos, "O boletim deste jogo ainda não traz "+t.Eq[x].Nome+"."+presume)
	} else if len(bol) == 0 {
		p.Avisos = append(p.Avisos, "Não há boletim publicado para esta data. Ninguém foi tratado como ausente por lesão.")
	}
	for _, l := range bol {
		if l.Em > p.Boletim {
			p.Boletim = l.Em
		}
	}
	pc, pf := f.Placar(j.Casa, j.Fora)
	casa := t.projetarTime(j.Casa, lim, bol, prc, forcar)
	fora := t.projetarTime(j.Fora, lim, bol, prf, forcar)
	p.Descanso = [2]int{t.descanso(j.Casa, j.Data), t.descanso(j.Fora, j.Data)}
	// A diferença vem do modelo de elenco; o total de pontos, do ritmo recente
	// de ataque e defesa das duas equipes.
	m := a.mundoEm(t, lim)
	x := m.atributosCom(j, m.elenco(j.Casa, bol, prc, forcar, false), m.elenco(j.Fora, bol, prf, forcar, false), t.marcados(j.Casa, lim, j.Data), t.marcados(j.Fora, lim, j.Data))
	mg, tot := margem(x), pc+pf
	pc, pf = (tot+mg)/2, (tot-mg)/2
	ajuste := func(time int64, pres map[int64]presumida, sinal, seguido float64) float64 {
		atual, pleno := m.elenco(time, bol, pres, forcar, false), m.elenco(time, bol, pres, forcar, true)
		s := sinal * seguido
		for k := range atual {
			s += pesos.X[nCtx+k] * (atual[k] - pleno[k])
		}
		return s
	}
	ac, af := ajuste(j.Casa, prc, 1, x[1]*pesos.X[1]), ajuste(j.Fora, prf, -1, x[2]*pesos.X[2])
	p.PtsCasa, p.PtsFora = Num(pc), Num(pf)
	p.Chance = Num(100 * phi(mg/pesos.Sigma))
	p.AjCasa, p.AjFora = Num(ac), Num(af)
	rng := rand.New(rand.NewPCG(p.Semente, 2026))
	p.Casa, p.Fora = distribuir(casa, pc, rng), distribuir(fora, pf, rng)
	for _, l := range [][]ProjJogador{p.Casa, p.Fora} {
		for i := range l {
			if v, ok := m.Valor(l[i].PID); ok {
				l[i].Valor = Num(v)
			}
		}
	}
	if m.parcial {
		p.Avisos = append(p.Avisos, "As duas temporadas anteriores não estão todas instaladas. O valor dos atletas usa um histórico menor.")
	}
	if f.N[j.Casa] < 5 || f.N[j.Fora] < 5 {
		p.Avisos = append(p.Avisos, "Poucos jogos nesta temporada: a estimativa ainda depende da temporada anterior.")
	}
	return p, nil
}

// Chance é o resumo usado nos cartões de jogo: a mesma conta de Prever, sem as
// distribuições individuais.
type Chance struct {
	Casa    any `json:"casa"` // chance do mandante, em %
	PtsCasa any `json:"pc"`
	PtsFora any `json:"pf"`
}

// Chances calcula jogos de uma vez com dados anteriores à data
// de cada um.
func (a *Acervo) Chances(t *Temporada, js []*base.Jogo, corte string) map[string]Chance {
	r := map[string]Chance{}
	for _, j := range js {
		if t.Eq[j.Casa] == nil || t.Eq[j.Fora] == nil { // vaga ainda não definida
			continue
		}
		lim, bol := limite(j, corte), t.boletimPara(j, corte)
		c, f := a.ForcaEm(t, lim).Placar(j.Casa, j.Fora)
		m := a.mundoEm(t, lim)
		mg, tot := margem(m.atributosCom(j, m.elenco(j.Casa, bol, t.presumir(j.Casa, j, lim, bol), nil, false), m.elenco(j.Fora, bol, t.presumir(j.Fora, j, lim, bol), nil, false), t.marcados(j.Casa, lim, j.Data), t.marcados(j.Fora, lim, j.Data))), c+f
		r[j.ID] = Chance{Num(100 * phi(mg/pesos.Sigma)), Num((tot + mg) / 2), Num((tot - mg) / 2)}
	}
	return r
}

var leste, _ = time.LoadLocation("America/New_York")

// InicioLeste devolve o início no horário dos boletins; vazio se desconhecido.
func InicioLeste(j *base.Jogo) string {
	x, err := time.Parse("2006-01-02T15:04Z07:00", j.Inicio)
	if err != nil {
		return ""
	}
	return x.In(leste).Format("2006-01-02 15:04")
}

func semente(id string) uint64 {
	h := uint64(14695981039346656037)
	for _, c := range []byte(id) {
		h = (h ^ uint64(c)) * 1099511628211
	}
	return h
}

func (t *Temporada) descanso(time int64, data string) int {
	u := ""
	for i := range t.Jogos {
		j := &t.Jogos[i]
		if (j.Casa == time || j.Fora == time) && j.Data < data && j.Data > u {
			u = j.Data
		}
	}
	if u == "" {
		return 99
	}
	return Dias(u, data)
}

type cand struct {
	pid    int64
	nome   string
	min    float64
	ch     float64
	status string
	tit    float64
	am     []*base.Atuacao
	med    map[int]float64
}

// projetarTime devolve o elenco com 240 minutos distribuídos.
func (t *Temporada) projetarTime(time int64, antesDe string, bol map[int64]base.Lesao, pres map[int64]presumida, forcar map[int64]int) []*cand {
	pst := t.ChancePorStatus(antesDe)
	var rec []string
	for i := len(t.Jogos) - 1; i >= 0 && len(rec) < 10; i-- {
		if j := &t.Jogos[i]; j.Final && j.Data < antesDe && (j.Casa == time || j.Fora == time) {
			rec = append(rec, j.ID)
		}
	}
	recente, perdeu, tem := map[int64]bool{}, map[int64]int{}, false
	for _, l := range bol {
		tem = tem || l.Time == time
	}
	for g, id := range rec {
		for _, a := range t.AtuJogo[id] {
			if a.Time == time && a.Jogou() {
				if !recente[a.PID] {
					perdeu[a.PID] = g
				}
				recente[a.PID] = true
			}
		}
	}
	// Quem voltou ao boletim depois de longa ausência também pode jogar.
	for pid := range bol {
		if tm, _ := t.ultimoTime(pid, antesDe); tm == time {
			recente[pid] = true
		}
	}
	for pid := range forcar {
		if tm, _ := t.ultimoTime(pid, antesDe); tm == time {
			recente[pid] = true
		}
	}
	var cs []*cand
	for pid := range recente {
		tm, k := t.ultimoTime(pid, antesDe)
		if tm != time { // trocado: não pertence mais a esta equipe
			continue
		}
		c := &cand{pid: pid, nome: t.NomeDe(pid), ch: 1, status: "Sem registro no boletim"}
		as := t.AtuPID[pid][:k+1]
		w, sm, st := 0., 0., 0.
		for i := len(as) - 1; i >= 0; i-- {
			if !as[i].Jogou() {
				continue
			}
			c.am = append(c.am, as[i])
			if n := len(c.am); n <= 12 {
				x := math.Pow(.85, float64(n-1))
				w += x
				sm += x * float64(as[i].Seg) / 60
				if as[i].Titular {
					st += x
				}
			}
		}
		if w == 0 {
			continue
		}
		c.min, c.tit = sm/w, st/w
		if l, ok := bol[pid]; ok {
			c.status, c.ch = l.Status, pst[l.Status]
			if l.Status == "Out" {
				c.ch = 0
			}
		} else if s, ok := pres[pid]; ok {
			if c.status, c.ch = s.status, s.chance; c.ch == seguir {
				c.ch = chanceSeguir(c.min)
			}
		} else if tem {
			c.ch = foraDaLista(perdeu[pid], c.min)
		}
		if v, ok := forcar[pid]; ok {
			c.ch, c.status = float64(v), map[int]string{0: "Simulado: fora", 1: "Simulado: joga"}[v]
		}
		cs = append(cs, c)
	}
	sort.Slice(cs, func(a, b int) bool {
		if cs[a].min != cs[b].min {
			return cs[a].min > cs[b].min
		}
		return cs[a].pid < cs[b].pid
	})
	distMin(cs)
	return cs
}

// distMin reparte 240 minutos conforme a média recente vezes a chance de jogar,
// com teto de 42 minutos e no máximo 11 atletas na rotação.
func distMin(cs []*cand) {
	n := 0
	soma := 0.
	for _, c := range cs {
		c.min *= c.ch
	}
	sort.SliceStable(cs, func(a, b int) bool { return cs[a].min > cs[b].min })
	for _, c := range cs {
		if n >= 11 || c.min < 2 {
			c.min = 0
			continue
		}
		n++
		soma += c.min
	}
	for it := 0; it < 30 && soma > 0; it++ {
		k := 240 / soma
		soma = 0
		for _, c := range cs {
			c.min = math.Min(42, c.min*k)
			soma += c.min
		}
		if math.Abs(soma-240) < .01 {
			break
		}
	}
}

func distribuir(cs []*cand, pts float64, rng *rand.Rand) []ProjJogador {
	bruto := make([]float64, len(cs))
	tot := 0.
	taxa := func(c *cand, f func(*base.Atuacao) float64) float64 {
		s, m := 0., 0.
		for i, a := range c.am {
			w := math.Pow(.97, float64(i))
			s += w * f(a)
			m += w * float64(a.Seg) / 60
		}
		return s / math.Max(m, 1)
	}
	fs := []func(*base.Atuacao) float64{
		func(a *base.Atuacao) float64 { return float64(a.PTS) }, func(a *base.Atuacao) float64 { return float64(a.ORB + a.DRB) },
		func(a *base.Atuacao) float64 { return float64(a.AST) }, func(a *base.Atuacao) float64 { return float64(a.STL) },
		func(a *base.Atuacao) float64 { return float64(a.BLK) }}
	nomes := []string{"pts", "reb", "ast", "stl", "blk"}
	for i, c := range cs {
		bruto[i] = taxa(c, fs[0]) * c.min
		tot += bruto[i]
	}
	k := 1.
	if tot > 0 {
		k = pts / tot // as médias individuais somam o placar da equipe
	}
	ord := make([]int, len(cs))
	for i := range ord {
		ord[i] = i
	}
	sort.SliceStable(ord, func(a, b int) bool { return cs[ord[a]].tit*cs[ord[a]].ch > cs[ord[b]].tit*cs[ord[b]].ch })
	titular := map[int]bool{}
	for _, i := range ord[:min(5, len(ord))] {
		titular[i] = cs[i].min > 0
	}
	out := []ProjJogador{}
	for i, c := range cs {
		p := ProjJogador{PID: c.pid, Nome: c.nome, Status: c.status, Titular: titular[i], Chance: Num(100 * c.ch), Min: Num(c.min), Media: map[string]any{}, P10: map[string]any{}, P90: map[string]any{}, Amostra: len(c.am)}
		if c.min > 0 {
			mt := [5]float64{}
			for q, f := range fs {
				mt[q] = taxa(c, f) * c.min
			}
			mt[0] = bruto[i] * k
			sm := make([][]float64, 6)
			dd, td := 0, 0
			// cada reamostragem sorteia uma atuação passada, mais recente com mais chance
			for r := 0; r < Reamostragens; r++ {
				ix := int(math.Pow(rng.Float64(), 1.4) * float64(len(c.am)))
				a := c.am[min(ix, len(c.am)-1)]
				jogou := rng.Float64() < c.ch
				dez, pra := 0, 0.
				for q, f := range fs {
					m := taxaMedia(c, q, f)
					x := 0.
					if jogou {
						alvo := mt[q] / math.Max(c.ch, .01)
						if m > 0 {
							x = f(a) * alvo / m
						}
					}
					x = math.Round(x)
					if x >= 10 {
						dez++
					}
					if q < 3 {
						pra += x
					}
					sm[q] = append(sm[q], x)
				}
				sm[5] = append(sm[5], pra)
				if dez >= 2 {
					dd++
				}
				if dez >= 3 {
					td++
				}
			}
			for q, n := range append(nomes, "pra") {
				sort.Float64s(sm[q])
				p.P10[n], p.P90[n] = Num(Quantil(sm[q], .1)), Num(Quantil(sm[q], .9))
				if q < 5 {
					p.Media[n] = Num(mt[q])
				}
			}
			p.Media["pra"] = Num(mt[0] + mt[1] + mt[2])
			p.DD, p.TD = Num(100*float64(dd)/Reamostragens), Num(100*float64(td)/Reamostragens)
		}
		out = append(out, p)
	}
	sort.SliceStable(out, func(a, b int) bool { return f64(out[a].Min) > f64(out[b].Min) })
	return out
}

// taxaMedia é a média simples por jogo do atleta, usada para reescalar sorteios.

func taxaMedia(c *cand, q int, f func(*base.Atuacao) float64) float64 {
	if c.med == nil {
		c.med = map[int]float64{}
	}
	if v, ok := c.med[q]; ok {
		return v
	}
	s, w := 0., 0.
	n := float64(len(c.am))
	for i, a := range c.am { // mesma distribuição do sorteio
		p := math.Pow(float64(i+1)/n, 1/1.4) - math.Pow(float64(i)/n, 1/1.4)
		s += p * f(a)
		w += p
	}
	c.med[q] = s / w
	return c.med[q]
}
