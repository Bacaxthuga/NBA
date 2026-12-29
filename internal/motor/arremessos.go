package motor

import (
	"cmp"
	"math"
	"slices"
	"strings"

	"quadranba/internal/base"
)

// Tentativas equivalentes da taxa dos pares usadas para suavizar amostras pequenas.
const Suavizacao = 25.0

type FiltroArr struct {
	Pos     string // posição usada na referência
	Per     int    // 0 = todos; 5 = prorrogações
	Tipo    string
	Placar  string // perdendo, empatado, vencendo, clutch
	DistMin int
	DistMax int
	Zona    string
	Ret     []float64 // x1,y1,x2,y2 em décimos de pé
}

func Finalizacao(tipo string) string {
	t := strings.ToLower(tipo)
	switch {
	case strings.Contains(t, "dunk"):
		return "Enterrada"
	case strings.Contains(t, "layup") || strings.Contains(t, "finger roll"):
		return "Bandeja"
	case strings.Contains(t, "hook"):
		return "Gancho"
	case strings.Contains(t, "tip"):
		return "Tapinha"
	case strings.Contains(t, "float"):
		return "Floater"
	case strings.Contains(t, "step back"):
		return "Step back"
	case strings.Contains(t, "pull"):
		return "Pull-up"
	case strings.Contains(t, "fade") || strings.Contains(t, "turnaround"):
		return "Fadeaway ou giro"
	default:
		return "Jump shot"
	}
}

func (f *FiltroArr) passa(a *base.Arremesso) bool {
	if f.Per > 0 && !(int(a.Per) == f.Per || (f.Per == 5 && a.Per > 4)) {
		return false
	}
	if f.Tipo != "" && Finalizacao(a.Tipo) != f.Tipo {
		return false
	}
	switch f.Placar {
	case "perdendo":
		if a.Marg >= 0 {
			return false
		}
	case "empatado":
		if a.Marg != 0 {
			return false
		}
	case "vencendo":
		if a.Marg <= 0 {
			return false
		}
	case "clutch": // últimos 5 min do 4º período ou prorrogação, diferença de até 5
		if a.Per < 4 || a.Rel > 300 || a.Marg > 5 || a.Marg < -5 {
			return false
		}
	}
	if int(a.Dist) < f.DistMin || (f.DistMax > 0 && int(a.Dist) > f.DistMax) {
		return false
	}
	if f.Zona != "" && a.Zona != f.Zona {
		return false
	}
	if len(f.Ret) == 4 {
		x, y := float64(a.X), float64(a.Y)
		return a.Loc && x >= math.Min(f.Ret[0], f.Ret[2]) && x <= math.Max(f.Ret[0], f.Ret[2]) && y >= math.Min(f.Ret[1], f.Ret[3]) && y <= math.Max(f.Ret[1], f.Ret[3])
	}
	return true
}

type Taxa struct{ C, T float64 }

func (x Taxa) P() float64 { return Div(x.C, x.T) }

// Modelo estima a chance de acerto de cada tentativa a partir dos pares:
// valor → região → distância → finalização → contexto. Cada nível é puxado
// para o anterior quando tem poucas tentativas.
type Modelo struct {
	n [5]map[string]Taxa
}

const forca = 60.0

func chaves(a *base.Arremesso) [5]string {
	v := "2"
	if a.Val == 3 {
		v = "3"
	}
	z := v + a.Zona
	d := z + string(rune('a'+min(int(a.Dist)/3, 14)))
	f := d + Finalizacao(a.Tipo)
	c := f
	if a.Rel <= 2 {
		c += "!fim"
	} else if a.Per >= 4 && a.Rel <= 300 && a.Marg >= -5 && a.Marg <= 5 {
		c += "!clutch"
	}
	return [5]string{v, z, d, f, c}
}

func NovoModelo() *Modelo {
	m := &Modelo{}
	for i := range m.n {
		m.n[i] = map[string]Taxa{}
	}
	return m
}

func (m *Modelo) Add(a *base.Arremesso, sinal float64) {
	for i, k := range chaves(a) {
		x := m.n[i][k]
		x.T += sinal
		if a.Made {
			x.C += sinal
		}
		m.n[i][k] = x
	}
}

// Prob devolve NaN sem nenhuma tentativa de pares com o mesmo valor. O
// resultado do próprio lance nunca é consultado.
func (m *Modelo) Prob(a *base.Arremesso) float64 {
	ks := chaves(a)
	x := m.n[0][ks[0]]
	if x.T == 0 {
		return math.NaN()
	}
	p := x.P()
	for i := 1; i < 5; i++ {
		x = m.n[i][ks[i]]
		p = (x.C + forca*p) / (x.T + forca)
	}
	return p
}

type LinhaZona struct {
	Zona     string `json:"zona"`
	C        int    `json:"c"`
	T        int    `json:"t"`
	Freq     any    `json:"freq"`
	FG       any    `json:"fg"`
	XFG      any    `json:"xfg"`
	Dif      any    `json:"dif"`
	Pares    any    `json:"pares"`
	ParesT   int    `json:"paresT"`
	ParesFrq any    `json:"paresFreq"`
	Ajust    any    `json:"ajustado"`
	PPT      any    `json:"ppt"`
	XPPT     any    `json:"xppt"`
	Pequena  bool   `json:"pequena"`
}

type PontoArr struct {
	*base.Arremesso
	Fin  string `json:"fin"`
	XP   any    `json:"xp"`
	Data string `json:"data"`
	Adv  int64  `json:"adv"`
}

type ResArr struct {
	Pontos      []PontoArr  `json:"pontos"`
	Zonas       []LinhaZona `json:"zonas"`
	Total       LinhaZona   `json:"total"`
	ShotMaking  any         `json:"shotMaking"`
	ShotQuality any         `json:"shotQuality"`
	Posicao     string      `json:"posicao"`
	Posicoes    []string    `json:"posicoes"`
	PosOrigem   string      `json:"posOrigem"`
	NPares      int         `json:"nPares"`
	SemLocal    int         `json:"semLocal"`
	Metodo      string      `json:"metodo"`
	Tipos       []string    `json:"tipos"`
}

// MapaJogador compara o jogador com os demais da mesma posição, temporada e fase.
func (t *Temporada) MapaJogador(pid int64, r Recorte, f FiltroArr) (*ResArr, error) {
	arr, err := t.Arremessos()
	if err != nil {
		return nil, err
	}
	ps := t.Posicoes(pid)
	res := &ResArr{Posicoes: ps, PosOrigem: "posição detalhada da fonte", Pontos: []PontoArr{}, Zonas: []LinhaZona{}}
	res.Posicao = f.Pos
	valida := false
	for _, p := range ps {
		valida = valida || p == f.Pos
	}
	if !valida {
		res.Posicao = ""
		if len(ps) > 0 {
			res.Posicao = ps[0]
		}
	}
	if len(res.Posicao) == 1 && res.Posicao != "C" {
		res.PosOrigem = "posição ampla (" + res.Posicao + "): a fonte não detalha PG, SG, SF ou PF para este atleta"
	}
	// A referência usa a temporada e a fase inteiras até o corte.
	ref := Recorte{Fase: r.Fase, Corte: r.Corte}
	sel := map[string]bool{}
	for _, a := range t.Atuacoes(pid, r) {
		sel[a.Jogo] = true
	}
	pares := map[int64]bool{}
	ehPar := map[int64]bool{}
	for p := range t.Cad {
		if p != pid && res.Posicao != "" && t.EhDaPosicao(p, res.Posicao) {
			ehPar[p] = true
		}
	}
	m := NovoModelo()
	zp := map[string]Taxa{}
	var totP Taxa
	vis := map[string]bool{}
	for i := range t.Jogos {
		vis[t.Jogos[i].ID] = ref.Visivel(&t.Jogos[i])
	}
	var meus []*base.Arremesso
	fsz := f // a referência respeita finalização, período, placar e distância
	for i := range arr {
		a := &arr[i]
		if !vis[a.Jogo] {
			continue
		}
		if a.PID == pid {
			if sel[a.Jogo] && f.passa(a) {
				meus = append(meus, a)
			}
			continue
		}
		if !ehPar[a.PID] {
			continue
		}
		m.Add(a, 1)
		if fsz.passa(a) {
			pares[a.PID] = true
			x := zp[a.Zona]
			x.T++
			totP.T++
			if a.Made {
				x.C++
				totP.C++
			}
			zp[a.Zona] = x
		}
	}
	res.NPares = len(pares)
	res.Metodo = "Média das tentativas dos pares por valor da cesta, região, distância (faixas de 3 pés), finalização e contexto (fim de período ou clutch). Faixas com poucas tentativas são puxadas para a faixa mais ampla, com peso de 60 tentativas."
	if len(ehPar) == 0 {
		res.Metodo = "sem referência: a posição do atleta não está registrada nesta temporada"
	}
	type ac struct{ c, t, xp, xn, pts, xpts float64 }
	z := map[string]*ac{}
	tot := &ac{}
	tipos := map[string]int{}
	for _, a := range meus {
		p := m.Prob(a)
		j := t.JogoIdx[a.Jogo]
		res.Pontos = append(res.Pontos, PontoArr{a, Finalizacao(a.Tipo), Num(p), j.Data, Adversario(j, a.Time)})
		tipos[Finalizacao(a.Tipo)]++
		if !a.Loc {
			res.SemLocal++
		}
		if z[a.Zona] == nil {
			z[a.Zona] = &ac{}
		}
		for _, c := range []*ac{z[a.Zona], tot} {
			c.t++
			if a.Made {
				c.c++
				c.pts += float64(a.Val)
			}
			if !math.IsNaN(p) {
				c.xp += p
				c.xn++
				c.xpts += p * float64(a.Val)
			}
		}
	}
	for k := range tipos {
		res.Tipos = append(res.Tipos, k)
	}
	slices.SortFunc(res.Tipos, func(a, b string) int { return cmp.Or(tipos[b]-tipos[a], cmp.Compare(a, b)) })
	linha := func(nome string, c *ac, par Taxa) LinhaZona {
		l := LinhaZona{Zona: nome, C: int(c.c), T: int(c.t), Freq: Num(100 * Div(c.t, tot.t)), FG: Num(100 * Div(c.c, c.t)), XFG: Num(100 * Div(c.xp, c.xn)),
			Dif: Num(ShotMaking(c.c, c.t, c.xp, c.xn)), Pares: Num(100 * par.P()), ParesT: int(par.T), ParesFrq: Num(100 * Div(par.T, totP.T)),
			PPT: Num(Div(c.pts, c.t)), XPPT: Num(Div(c.xpts, c.xn)), Pequena: c.t < Suavizacao}
		if par.T > 0 {
			l.Ajust = Num(100 * (c.c + Suavizacao*par.P()) / (c.t + Suavizacao))
		}
		return l
	}
	for _, nome := range append(append([]string{}, base.Zonas...), base.ZSem) {
		if z[nome] != nil {
			res.Zonas = append(res.Zonas, linha(nome, z[nome], zp[nome]))
		}
	}
	res.Total = linha("Total", tot, totP)
	res.ShotMaking, res.ShotQuality = res.Total.Dif, res.Total.XPPT
	return res, nil
}

// ShotMaking é FG% real menos FG% esperado, em pontos percentuais.
func ShotMaking(certos, tent, somaProb, nProb float64) float64 {
	return 100 * (Div(certos, tent) - Div(somaProb, nProb))
}
