package motor

import (
	"math"
	"sort"

	"quadranba/internal/base"
)

// Soma acumula box scores.
type Soma struct {
	J, V, Tit                                                                 int
	Seg                                                                       float64
	FGM, FGA, FG3M, FG3A, FTM, FTA, ORB, DRB, AST, STL, BLK, TOV, PF, PTS, PM float64
	DD, TD                                                                    int
}

func (s *Soma) Add(a *base.Atuacao, venceu bool) {
	s.J++
	if venceu {
		s.V++
	}
	if a.Titular {
		s.Tit++
	}
	s.Seg += float64(a.Seg)
	s.FGM += float64(a.FGM)
	s.FGA += float64(a.FGA)
	s.FG3M += float64(a.FG3M)
	s.FG3A += float64(a.FG3A)
	s.FTM += float64(a.FTM)
	s.FTA += float64(a.FTA)
	s.ORB += float64(a.ORB)
	s.DRB += float64(a.DRB)
	s.AST += float64(a.AST)
	s.STL += float64(a.STL)
	s.BLK += float64(a.BLK)
	s.TOV += float64(a.TOV)
	s.PF += float64(a.PF)
	s.PTS += float64(a.PTS)
	s.PM += float64(a.PM)
	switch dezenas(a) {
	case 2:
		s.DD++
	case 3, 4, 5:
		s.DD++
		s.TD++
	}
}

func dezenas(a *base.Atuacao) int {
	n := 0
	for _, v := range []int32{a.PTS, a.ORB + a.DRB, a.AST, a.STL, a.BLK} {
		if v >= 10 {
			n++
		}
	}
	return n
}

func (s *Soma) Somar(o Soma) {
	s.J += o.J
	s.V += o.V
	s.Tit += o.Tit
	s.DD += o.DD
	s.TD += o.TD
	a, b := s.campos(), o.campos()
	for i := range a {
		*a[i] += *b[i]
	}
}

func (s *Soma) campos() []*float64 {
	return []*float64{&s.Seg, &s.FGM, &s.FGA, &s.FG3M, &s.FG3A, &s.FTM, &s.FTA, &s.ORB, &s.DRB, &s.AST, &s.STL, &s.BLK, &s.TOV, &s.PF, &s.PTS, &s.PM}
}

// Div devolve NaN quando o denominador é zero: ausente é diferente de zero.
func Div(a, b float64) float64 {
	if b == 0 {
		return math.NaN()
	}
	return a / b
}

func TS(pts, fga, fta float64) float64 { return 100 * Div(pts, 2*(fga+.44*fta)) }

// GameScore de John Hollinger.
func GameScore(s *Soma) float64 {
	return s.PTS + .4*s.FGM - .7*s.FGA - .4*(s.FTA-s.FTM) + .7*s.ORB + .3*s.DRB + s.STL + .7*s.AST + .7*s.BLK - .4*s.PF - s.TOV
}

// Quadra são as posses com o jogador (ou grupo) em quadra ou fora dela.
type Quadra struct {
	PA, PD, PTA, PTD float64 // posses e pontos, ataque e defesa
	Seg              float64
}

func (q *Quadra) ORtg() float64 { return 100 * Div(q.PTA, q.PA) }
func (q *Quadra) DRtg() float64 { return 100 * Div(q.PTD, q.PD) }
func (q *Quadra) Net() float64  { return q.ORtg() - q.DRtg() }

func (q *Quadra) add(p *base.Posse, ataque bool) {
	n := 0.
	if p.Vale {
		n = 1
	}
	if ataque {
		q.PA += n
		q.PTA += float64(p.Pts)
	} else {
		q.PD += n
		q.PTD += float64(p.Pts)
	}
	q.Seg += float64(p.Ini - p.Fim)
}

// Linha é o agregado de um jogador no recorte.
type Linha struct {
	PID     int64
	Nome    string
	Total   Soma
	PorTime map[int64]*Soma
	Times   []int64 // em ordem cronológica
	Datas   map[int64][2]string
	EqSoma  Soma // equipe nos jogos em que ele atuou
	AdvSoma Soma
	On, Off Quadra
	JogosOn int
}

func (t *Temporada) venceu(j *base.Jogo, time int64) bool {
	return (j.Casa == time) == (j.PC > j.PF)
}

func Adversario(j *base.Jogo, time int64) int64 {
	if j.Casa == time {
		return j.Fora
	}
	return j.Casa
}

// TimeJogo soma a equipe em cada jogo.
func (t *Temporada) TimeJogo() map[string]map[int64]*Soma {
	return memo(t, "timejogo", func() map[string]map[int64]*Soma {
		r := map[string]map[int64]*Soma{}
		for i := range t.Atu {
			a := &t.Atu[i]
			if r[a.Jogo] == nil {
				r[a.Jogo] = map[int64]*Soma{}
			}
			s := r[a.Jogo][a.Time]
			if s == nil {
				s = &Soma{}
				r[a.Jogo][a.Time] = s
			}
			s.Add(a, false)
			s.J, s.Tit, s.DD, s.TD = 1, 0, 0, 0
		}
		for id, m := range r {
			j := t.JogoIdx[id]
			for tm, s := range m {
				s.V = 0
				if t.venceu(j, tm) {
					s.V = 1
				}
				s.PM = float64(j.PC - j.PF)
				if tm == j.Fora {
					s.PM = -s.PM
				}
			}
		}
		return r
	})
}

// Linhas agrega todos os jogadores do recorte, incluindo posses em quadra.
func (t *Temporada) Linhas(r Recorte) map[int64]*Linha {
	return memo(t, "linhas"+r.chave(), func() map[int64]*Linha {
		s := t.selecionar(r)
		tj := t.TimeJogo()
		res := map[int64]*Linha{}
		quem := map[string]map[int64][]*Linha{} // jogo -> time -> linhas
		for pid := range t.AtuPID {
			as := t.atuacoes(s, pid)
			if len(as) == 0 {
				continue
			}
			l := &Linha{PID: pid, Nome: as[0].Nome, PorTime: map[int64]*Soma{}, Datas: map[int64][2]string{}}
			for _, a := range as {
				j := t.JogoIdx[a.Jogo]
				v := t.venceu(j, a.Time)
				l.Total.Add(a, v)
				if l.PorTime[a.Time] == nil {
					l.PorTime[a.Time] = &Soma{}
					l.Times = append(l.Times, a.Time)
					l.Datas[a.Time] = [2]string{j.Data, j.Data}
				}
				l.PorTime[a.Time].Add(a, v)
				l.Datas[a.Time] = [2]string{l.Datas[a.Time][0], j.Data}
				l.EqSoma.Somar(*tj[a.Jogo][a.Time])
				if o := tj[a.Jogo][Adversario(j, a.Time)]; o != nil {
					l.AdvSoma.Somar(*o)
				}
				if quem[a.Jogo] == nil {
					quem[a.Jogo] = map[int64][]*Linha{}
				}
				quem[a.Jogo][a.Time] = append(quem[a.Jogo][a.Time], l)
			}
			res[pid] = l
		}
		pos, _ := t.Posses()
		for i := range pos {
			p := &pos[i]
			q := quem[p.Jogo]
			if q == nil {
				continue
			}
			o, d := p.Ataque(), p.Defesa()
			for _, l := range q[p.Atk] {
				if tem(o, l.PID) {
					l.On.add(p, true)
				} else {
					l.Off.add(p, true)
				}
			}
			for _, l := range q[p.Def] {
				if tem(d, l.PID) {
					l.On.add(p, false)
				} else {
					l.Off.add(p, false)
				}
			}
		}
		return res
	})
}

func tem(v [5]int64, p int64) bool {
	return v[0] == p || v[1] == p || v[2] == p || v[3] == p || v[4] == p
}

// Valores calcula as métricas de uma linha. NaN significa indisponível.
func Valores(l *Linha) map[string]float64 {
	s, e, o := &l.Total, &l.EqSoma, &l.AdvSoma
	min := s.Seg / 60
	emin := e.Seg / 60
	reb := s.ORB + s.DRB
	posses := l.On.PA
	v := map[string]float64{
		"j": float64(s.J), "tit": float64(s.Tit), "v": float64(s.V), "mint": min, "min": Div(min, float64(s.J)),
		"pts": s.PTS, "reb": reb, "orb": s.ORB, "drb": s.DRB, "ast": s.AST, "stl": s.STL, "blk": s.BLK, "tov": s.TOV, "pf": s.PF, "pm": s.PM,
		"fgm": s.FGM, "fga": s.FGA, "fg3m": s.FG3M, "fg3a": s.FG3A, "ftm": s.FTM, "fta": s.FTA, "dd": float64(s.DD), "td": float64(s.TD),
		"fg": 100 * Div(s.FGM, s.FGA), "fg3": 100 * Div(s.FG3M, s.FG3A), "ft": 100 * Div(s.FTM, s.FTA),
		"ts": TS(s.PTS, s.FGA, s.FTA), "efg": 100 * Div(s.FGM+.5*s.FG3M, s.FGA),
		"tpar": 100 * Div(s.FG3A, s.FGA), "ftr": Div(s.FTA, s.FGA),
		"usg":  100 * Div((s.FGA+.44*s.FTA+s.TOV)*emin/5, min*(e.FGA+.44*e.FTA+e.TOV)),
		"astp": 100 * Div(s.AST, min/(emin/5)*e.FGM-s.FGM),
		"tovp": 100 * Div(s.TOV, s.FGA+.44*s.FTA+s.TOV),
		"orbp": 100 * Div(s.ORB*emin/5, min*(e.ORB+o.DRB)), "drbp": 100 * Div(s.DRB*emin/5, min*(e.DRB+o.ORB)),
		"rebp": 100 * Div(reb*emin/5, min*(e.ORB+e.DRB+o.ORB+o.DRB)),
		"stlp": 100 * Div(s.STL, l.On.PD), "blkp": 100 * Div(s.BLK*emin/5, min*(o.FGA-o.FG3A)),
		"asttov": Div(s.AST, s.TOV), "gs": Div(GameScore(s), float64(s.J)),
		"ortg": l.On.ORtg(), "drtg": l.On.DRtg(), "net": l.On.Net(), "onoff": l.On.Net() - l.Off.Net(),
		"offnet": l.Off.Net(), "posses": posses, "vit": 100 * Div(float64(s.V), float64(s.J)),
		"pace": 2880 * Div(l.On.PA+l.On.PD, 2*l.On.Seg), "pra": s.PTS + reb + s.AST,
	}
	return v
}

// Contagens que mudam com o modo de exibição.
var Contagens = map[string]bool{"pts": true, "reb": true, "orb": true, "drb": true, "ast": true, "stl": true, "blk": true, "tov": true, "pf": true,
	"pm": true, "fgm": true, "fga": true, "fg3m": true, "fg3a": true, "ftm": true, "fta": true, "pra": true}

// Modo converte contagens em total, por jogo, por 36 minutos ou por 100 posses.
func Modo(v map[string]float64, modo string) map[string]float64 {
	k := 1.
	switch modo {
	case "jogo", "":
		k = Div(1, v["j"])
	case "p36":
		k = Div(36, v["mint"])
	case "p100":
		k = Div(100, v["posses"])
	}
	r := make(map[string]float64, len(v))
	for c, x := range v {
		if Contagens[c] {
			x *= k
		}
		r[c] = x
	}
	return r
}

// Limpar troca NaN e infinito por nulo, para o JSON.
func Limpar(v map[string]float64) map[string]any {
	r := make(map[string]any, len(v))
	for k, x := range v {
		r[k] = Num(x)
	}
	return r
}

func Num(x float64) any {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return nil
	}
	return math.Round(x*1000) / 1000
}

// Percentil de x em vs (0 a 100), com empate pela metade.
func Percentil(vs []float64, x float64) float64 {
	if len(vs) == 0 || math.IsNaN(x) {
		return math.NaN()
	}
	i := sort.SearchFloat64s(vs, x)
	f := sort.Search(len(vs), func(k int) bool { return vs[k] > x })
	return 100 * (float64(i) + float64(f-i)/2) / float64(len(vs))
}

func Quantil(ord []float64, q float64) float64 {
	if len(ord) == 0 {
		return math.NaN()
	}
	p := q * float64(len(ord)-1)
	i := int(p)
	if i+1 >= len(ord) {
		return ord[len(ord)-1]
	}
	return ord[i] + (p-float64(i))*(ord[i+1]-ord[i])
}

// Posicoes devolve as posições registradas: a detalhada, quando existe, e as amplas.
func (t *Temporada) Posicoes(pid int64) []string {
	c := t.Cad[pid]
	if c == nil {
		return nil
	}
	if c.PosDet != "" && c.PosDet != "C" {
		r := []string{c.PosDet}
		if a, b, ok := cortar(c.Pos); ok {
			for _, p := range []string{a, b} {
				if ampla(c.PosDet) != p {
					r = append(r, p)
				}
			}
		}
		return r
	}
	if a, b, ok := cortar(c.Pos); ok {
		return []string{a, b}
	}
	if c.Pos != "" {
		return []string{c.Pos}
	}
	if c.PosDet != "" {
		return []string{c.PosDet}
	}
	return nil
}

func cortar(p string) (string, string, bool) {
	if len(p) == 3 && p[1] == '-' {
		return p[:1], p[2:], true
	}
	return "", "", false
}

func ampla(p string) string {
	switch p {
	case "PG", "SG", "G":
		return "G"
	case "SF", "PF", "F":
		return "F"
	case "C":
		return "C"
	}
	return ""
}

// PosAmpla é a primeira posição ampla (G, F ou C).
func (t *Temporada) PosAmpla(pid int64) string {
	if ps := t.Posicoes(pid); len(ps) > 0 {
		return ampla(ps[0])
	}
	return ""
}

// EhDaPosicao compara com uma posição detalhada ou ampla.
func (t *Temporada) EhDaPosicao(pid int64, pos string) bool {
	for _, p := range t.Posicoes(pid) {
		if p == pos || (len(pos) == 1 && ampla(p) == pos) {
			return true
		}
	}
	return false
}

// Idade em anos completos na data.
func Idade(nasc, data string) int {
	if len(nasc) < 10 || len(data) < 10 {
		return 0
	}
	a := int(data[0]-'0')*1000 + int(data[1]-'0')*100 + int(data[2]-'0')*10 + int(data[3]-'0')
	n := int(nasc[0]-'0')*1000 + int(nasc[1]-'0')*100 + int(nasc[2]-'0')*10 + int(nasc[3]-'0')
	i := a - n
	if data[5:10] < nasc[5:10] {
		i--
	}
	return i
}
