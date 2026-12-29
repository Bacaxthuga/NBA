package motor

import (
	"math"

	"quadranba/internal/base"
)

type PontoPlacar struct {
	S  int32 `json:"s"` // segundos desde o início
	PC int32 `json:"pc"`
	PF int32 `json:"pf"`
	WP any   `json:"wp"` // chance estimada do mandante, em %
	N  int32 `json:"n"`
}

type Corrida struct {
	Time int64 `json:"time"`
	Pts  int32 `json:"pts"`
	Ini  int32 `json:"ini"`
	Fim  int32 `json:"fim"`
}

type Decisivo struct {
	base.Lance
	S   int32 `json:"s"`
	Dif any   `json:"dif"` // mudança na chance do mandante, em pontos
}

type Central struct {
	Jogo       base.Jogo       `json:"jogo"`
	Placar     []PontoPlacar   `json:"placar"`
	Lances     []base.Lance    `json:"lances"`
	Arr        []PontoArr      `json:"arremessos"`
	Trechos    []Trecho        `json:"trechos"`
	Box        []*base.Atuacao `json:"box"`
	Quartos    map[int64][]any `json:"minPorQuarto"`
	Corridas   []Corrida       `json:"corridas"`
	Decisivos  []Decisivo      `json:"decisivos"`
	Viradas    int             `json:"viradas"`
	Empates    int             `json:"empates"`
	MaiorC     int32           `json:"maiorCasa"`
	MaiorF     int32           `json:"maiorFora"`
	Periodos   [][2]int32      `json:"periodos"`
	Metodo     string          `json:"metodoWP"`
	Incompleto bool            `json:"incompleto"`
}

// Decorrido converte período e tempo restante em segundos desde o início.
func Decorrido(per, rel int32) int32 {
	if per <= 4 {
		return per*720 - rel
	}
	return 2880 + (per-4)*300 - rel
}

// ChanceMandante trata a diferença final como normal. O peso da vantagem atual
// (px) e o da diferença esperada antes do jogo (pe) mudam com o tempo restante e
// foram ajustados com 6.300 jogos de 2018–19 a 2022–23. Nos 3.100 de 2023–24 a
// dezembro de 2026, o erro (log loss) foi 0,451, contra 0,511 da regra antiga, de
// 13 pontos de desvio e mando fixo. É uma estimativa, não um dado oficial.
func ChanceMandante(margem float64, resta int32, pre float64) float64 {
	if resta <= 0 {
		if margem > 0 {
			return 1
		}
		if margem < 0 {
			return 0
		}
		return .5
	}
	l := math.Log(float64(resta) / 2880)
	px, pe := math.Exp(-3.1294-.6688*l-.0396*l*l), math.Exp(-2.4906+.4206*l)
	return phi(margem*px + pre*pe)
}

func phi(z float64) float64 { return .5 * math.Erfc(-z/math.Sqrt2) }

// Central reúne o jogo inteiro; pre é a diferença esperada antes dele, a favor do mandante.
func (t *Temporada) Central(id string, pre float64) (*Central, error) {
	j := t.JogoIdx[id]
	if j == nil {
		return nil, nil
	}
	c := &Central{Jogo: *j, Box: t.AtuJogo[id], Trechos: t.Trechos(id), Quartos: map[int64][]any{}, Corridas: []Corrida{}, Decisivos: []Decisivo{},
		Metodo: "Parte da previsão feita antes do jogo e passa a valer cada vez mais a vantagem no placar, conforme o tempo acaba. Os pesos foram ajustados com jogos de 2018–19 a 2022–23 e conferidos nos de 2023–24 em diante: quando a estimativa ficou entre 70% e 90%, a equipe venceu 78% das vezes. É uma estimativa do Quadra NBA, não um dado oficial."}
	ls, err := t.LancesDoJogo(id)
	if err != nil {
		return nil, err
	}
	c.Lances = ls
	var pc, pf int32
	ultLider := 0
	c.Placar = append(c.Placar, PontoPlacar{0, 0, 0, Num(100 * ChanceMandante(0, 2880, pre)), 0})
	antes := ChanceMandante(0, 2880, pre)
	var cor Corrida
	fechar := func() {
		if cor.Pts >= 8 {
			c.Corridas = append(c.Corridas, cor)
		}
	}
	ultPer := int32(4)
	for i := range ls {
		if ls[i].Per > ultPer {
			ultPer = ls[i].Per
		}
	}
	for i := range ls {
		l := &ls[i]
		s := Decorrido(l.Per, l.Rel)
		if l.Tipo == "period" {
			continue
		}
		if l.PC == pc && l.PF == pf {
			continue
		}
		dc, df := l.PC-pc, l.PF-pf
		pc, pf = l.PC, l.PF
		tm, pts := j.Casa, dc
		if df > 0 {
			tm, pts = j.Fora, df
		}
		if tm != cor.Time {
			fechar()
			cor = Corrida{Time: tm, Ini: s}
		}
		cor.Pts += pts
		cor.Fim = s
		m := pc - pf
		c.MaiorC, c.MaiorF = max(c.MaiorC, m), max(c.MaiorF, -m)
		lid := 0
		if m > 0 {
			lid = 1
		} else if m < 0 {
			lid = -1
		} else {
			c.Empates++
		}
		if lid != 0 {
			if ultLider != 0 && lid != ultLider {
				c.Viradas++
			}
			ultLider = lid
		}
		fim := int32(2880)
		if l.Per > 4 {
			fim += (l.Per - 4) * 300
		}
		wp := ChanceMandante(float64(m), fim-s, pre)
		c.Placar = append(c.Placar, PontoPlacar{s, pc, pf, Num(100 * wp), l.N})
		if l.PID != 0 {
			c.Decisivos = append(c.Decisivos, Decisivo{*l, s, Num(100 * (wp - antes))})
		}
		antes = wp
	}
	fechar()
	c.Incompleto = j.Final && (pc != j.PC || pf != j.PF)
	ordenarPor(c.Decisivos, func(d Decisivo) float64 { return -math.Abs(f64(d.Dif)) })
	if len(c.Decisivos) > 12 {
		c.Decisivos = c.Decisivos[:12]
	}
	// Placar por período.
	var ac, af int32
	for p := int32(1); p <= ultPer; p++ {
		fc, ff := ac, af
		for i := range ls {
			if ls[i].Per == p {
				fc, ff = max(fc, ls[i].PC), max(ff, ls[i].PF)
			}
		}
		c.Periodos = append(c.Periodos, [2]int32{fc - ac, ff - af})
		ac, af = fc, ff
	}
	// Minutos por quarto, pelas posses em quadra.
	q := map[int64][]float64{}
	for _, p := range t.PossesDoJogo(id) {
		for _, v := range [][5]int64{p.Ataque(), p.Defesa()} {
			for _, pid := range v {
				if q[pid] == nil {
					q[pid] = make([]float64, ultPer)
				}
				if p.Per <= ultPer {
					q[pid][p.Per-1] += float64(p.Ini-p.Fim) / 60
				}
			}
		}
	}
	for pid, v := range q {
		for _, x := range v {
			c.Quartos[pid] = append(c.Quartos[pid], Num(x))
		}
	}
	arr, err := t.Arremessos()
	if err != nil {
		return nil, err
	}
	c.Arr = []PontoArr{}
	for i := range arr {
		if arr[i].Jogo == id {
			c.Arr = append(c.Arr, PontoArr{&arr[i], Finalizacao(arr[i].Tipo), nil, j.Data, Adversario(j, arr[i].Time)})
		}
	}
	return c, nil
}
