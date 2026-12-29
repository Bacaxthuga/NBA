package motor

import (
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"quadranba/internal/base"
)

// As tabelas de jogadas e rastreio são totais da fase inteira; o esforço vem por
// jogo; as transações trazem a data. Cada uma é lida só quando pedida.
type avancado struct {
	Jogadas  []base.Jogada
	Rastreio []base.Rastreio
	Esforco  map[string]*base.Esforco // jogo/pid
	TemEsf   bool
	Trans    []base.Transacao
}

func chaveEsf(jogo string, pid int64) string { return jogo + "/" + strconv.FormatInt(pid, 10) }

func (t *Temporada) Avancado() *avancado {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.avan == nil {
		a := &avancado{Esforco: map[string]*base.Esforco{}}
		p := func(n string) string { return filepath.Join(t.pasta, n+".parquet") }
		a.Jogadas, _ = base.Ler[base.Jogada](p("jogadas"))
		a.Rastreio, _ = base.Ler[base.Rastreio](p("rastreio"))
		a.Trans, _ = base.Ler[base.Transacao](p("transacoes"))
		for i := range a.Trans {
			a.Trans[i].PT = base.NotaPT(a.Trans[i].Texto)
		}
		e, _ := base.Ler[base.Esforco](p("esforco"))
		for i := range e {
			a.Esforco[chaveEsf(e[i].Jogo, e[i].PID)] = &e[i]
		}
		a.TemEsf = len(e) > 0
		t.avan = a
	}
	return t.avan
}

// FaseInteira diz se um total da fase inteira pode ser mostrado neste recorte.
func (r Recorte) FaseInteira() bool {
	return r.Corte == "" && (r.Periodo == "" || r.Periodo == "tudo") && (r.Fase == base.Regular || r.Fase == base.Playoff)
}

type LinhaEsforco struct {
	PID    int64   `json:"pid"`
	Nome   string  `json:"nome"`
	Time   int64   `json:"time"`
	Jogos  int     `json:"jogos"`
	Min    float64 `json:"min"`
	Cont   int     `json:"cont"`
	Cont2  int     `json:"cont2"`
	Cont3  int     `json:"cont3"`
	Desvio int     `json:"desvio"`
	Carga  int     `json:"carga"`
	Tela   int     `json:"tela"`
	TelaPt int     `json:"telapt"`
	Soltas int     `json:"soltas"`
	Bloq   int     `json:"bloq"`
}

// EsforcoDe soma os indicadores de esforço dos jogos que entram no recorte.
func (t *Temporada) EsforcoDe(r Recorte) []LinhaEsforco {
	av, s, out := t.Avancado(), t.selecionar(r), []LinhaEsforco{}
	if !av.TemEsf {
		return out
	}
	for pid := range t.AtuPID {
		l := LinhaEsforco{PID: pid}
		for _, a := range t.atuacoes(s, pid) {
			e := av.Esforco[chaveEsf(a.Jogo, pid)]
			if e == nil {
				continue
			}
			l.Time, l.Nome = a.Time, a.Nome
			l.Jogos++
			l.Min += float64(a.Seg) / 60
			l.Cont2 += int(e.Cont2)
			l.Cont3 += int(e.Cont3)
			l.Desvio += int(e.Desvio)
			l.Carga += int(e.Carga)
			l.Tela += int(e.Tela)
			l.TelaPt += int(e.TelaPt)
			l.Soltas += int(e.Soltas)
			l.Bloq += int(e.Bloq)
		}
		l.Cont = l.Cont2 + l.Cont3
		if l.Jogos > 0 {
			out = append(out, l)
		}
	}
	sort.Slice(out, func(a, b int) bool {
		return out[a].Min > out[b].Min || out[a].Min == out[b].Min && out[a].PID < out[b].PID
	})
	return out
}

// TransacoesAte devolve as notas até o corte, da mais nova para a mais antiga.
func (t *Temporada) TransacoesAte(corte string, time, pid int64) []base.Transacao {
	out := []base.Transacao{}
	p := strconv.FormatInt(pid, 10)
	for _, x := range t.Avancado().Trans {
		if (corte == "" || x.Data <= corte) && (time == 0 || x.Time == time) && (pid == 0 || strings.Contains(","+x.PIDs+",", ","+p+",")) {
			out = append(out, x)
		}
	}
	return out
}

// jogadasEquipe soma as posses dos atletas de cada equipe por tipo de jogada.
// Na defesa a fonte só classifica sete dos onze tipos.
func (t *Temporada) planoJogadas(atk, def int64, r Recorte) []LinhaPlano {
	if !r.FaseInteira() {
		return nil
	}
	a, d, l := map[string]Taxa{}, map[string]Taxa{}, map[string]Taxa{}
	var ta, td float64
	soma := func(m map[string]Taxa, j *base.Jogada) {
		x := m[j.Tipo]
		x.T += j.Pos
		x.C += j.Pts
		m[j.Tipo] = x
	}
	for i := range t.Avancado().Jogadas {
		j := &t.avan.Jogadas[i]
		if j.Fase != r.Fase {
			continue
		}
		if j.Lado == "A" {
			soma(l, j)
			if j.Time == atk {
				soma(a, j)
				ta += j.Pos
			}
		} else if j.Time == def {
			soma(d, j)
			td += j.Pos
		}
	}
	var out []LinhaPlano
	for n, x := range a {
		p := LinhaPlano{Tipo: n, Freq: Num(100 * x.T / ta), PPT: Num(x.P()), N: int(x.T), Liga: Num(l[n].P())}
		if y, ok := d[n]; ok {
			p.DFreq, p.DPPT, p.DN, p.Vant = Num(100*Div(y.T, td)), Num(y.P()), int(y.T), Num(x.P()+y.P()-2*l[n].P())
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].N > out[j].N || out[i].N == out[j].N && out[i].Tipo < out[j].Tipo })
	return out
}
