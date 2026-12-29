package motor

import (
	"cmp"
	"math"
	"path/filepath"
	"slices"
	"sort"

	"quadranba/internal/base"
)

// ResumoAno é o total de um atleta em uma temporada, fase e equipe.
type ResumoAno struct {
	Ano   int32   `parquet:"ano" json:"ano"`
	Fase  string  `parquet:"fase,dict" json:"fase"`
	PID   int64   `parquet:"pid" json:"pid"`
	Nome  string  `parquet:"nome,dict" json:"nome"`
	Time  int64   `parquet:"time" json:"time"`
	Sigla string  `parquet:"sigla,dict" json:"sigla"`
	Pos   string  `parquet:"pos,dict" json:"pos"`
	De    string  `parquet:"de,dict" json:"de"`
	Ate   string  `parquet:"ate,dict" json:"ate"`
	Nasc  string  `parquet:"nasc,dict" json:"nasc"`
	J     int32   `parquet:"j" json:"j"`
	V     int32   `parquet:"v" json:"v"`
	Tit   int32   `parquet:"tit" json:"tit"`
	DD    int32   `parquet:"dd" json:"dd"`
	TD    int32   `parquet:"td" json:"td"`
	Seg   float64 `parquet:"seg" json:"seg"`
	FGM   float64 `parquet:"fgm" json:"fgm"`
	FGA   float64 `parquet:"fga" json:"fga"`
	FG3M  float64 `parquet:"fg3m" json:"fg3m"`
	FG3A  float64 `parquet:"fg3a" json:"fg3a"`
	FTM   float64 `parquet:"ftm" json:"ftm"`
	FTA   float64 `parquet:"fta" json:"fta"`
	ORB   float64 `parquet:"orb" json:"orb"`
	DRB   float64 `parquet:"drb" json:"drb"`
	AST   float64 `parquet:"ast" json:"ast"`
	STL   float64 `parquet:"stl" json:"stl"`
	BLK   float64 `parquet:"blk" json:"blk"`
	TOV   float64 `parquet:"tov" json:"tov"`
	PF    float64 `parquet:"pf" json:"pf"`
	PTS   float64 `parquet:"pts" json:"pts"`
	PM    float64 `parquet:"pm" json:"pm"`
}

func (r *ResumoAno) Soma() Soma {
	return Soma{J: int(r.J), V: int(r.V), Tit: int(r.Tit), DD: int(r.DD), TD: int(r.TD), Seg: r.Seg, FGM: r.FGM, FGA: r.FGA, FG3M: r.FG3M, FG3A: r.FG3A,
		FTM: r.FTM, FTA: r.FTA, ORB: r.ORB, DRB: r.DRB, AST: r.AST, STL: r.STL, BLK: r.BLK, TOV: r.TOV, PF: r.PF, PTS: r.PTS, PM: r.PM}
}

func resumir(t *Temporada, corte string) []ResumoAno {
	type k struct {
		f    string
		p, t int64
	}
	m := map[k]*Soma{}
	d := map[k][2]string{}
	var ks []k
	for pid, as := range t.AtuPID {
		for _, a := range as {
			j := t.JogoIdx[a.Jogo]
			if !a.Jogou() || !j.Final || (corte != "" && j.Data > corte) {
				continue
			}
			c := k{j.Fase, pid, a.Time}
			if m[c] == nil {
				m[c] = &Soma{}
				d[c] = [2]string{j.Data, j.Data}
				ks = append(ks, c)
			}
			m[c].Add(a, t.venceu(j, a.Time))
			d[c] = [2]string{d[c][0], j.Data}
		}
	}
	sort.Slice(ks, func(a, b int) bool {
		x, y := ks[a], ks[b]
		if x.p != y.p {
			return x.p < y.p
		}
		if x.f != y.f {
			return x.f > y.f
		}
		return d[x][0] < d[y][0]
	})
	out := make([]ResumoAno, 0, len(ks))
	for _, c := range ks {
		s := m[c]
		r := ResumoAno{Ano: int32(t.Ano), Fase: c.f, PID: c.p, Nome: t.NomeDe(c.p), Time: c.t, Pos: t.PosAmpla(c.p), De: d[c][0], Ate: d[c][1],
			J: int32(s.J), V: int32(s.V), Tit: int32(s.Tit), DD: int32(s.DD), TD: int32(s.TD), Seg: s.Seg, FGM: s.FGM, FGA: s.FGA, FG3M: s.FG3M, FG3A: s.FG3A, FTM: s.FTM, FTA: s.FTA,
			ORB: s.ORB, DRB: s.DRB, AST: s.AST, STL: s.STL, BLK: s.BLK, TOV: s.TOV, PF: s.PF, PTS: s.PTS, PM: s.PM}
		if e := t.Eq[c.t]; e != nil {
			r.Sigla = e.Sigla
		}
		if x := t.Cad[c.p]; x != nil {
			r.Nasc = x.Nasc
		}
		out = append(out, r)
	}
	return out
}

// Carreiras reúne todas as temporadas instaladas em resumos leves.
type Carreiras struct {
	Todas []ResumoAno
	PID   map[int64][]*ResumoAno
	Nasc  map[int64]string
	Draft map[int64]base.Escolha
	Anos  map[int]bool // temporadas com resumo, instaladas ou não

	anuais map[int64][]Anual
}

func arquivoResumo(pasta string, ano int) string {
	return filepath.Join(pasta, itoa(ano), "resumo.parquet")
}

func itoa(n int) string {
	return string([]byte{byte('0' + n/1000%10), byte('0' + n/100%10), byte('0' + n/10%10), byte('0' + n%10)})
}

// Falta diz se algum ano da base, anterior a este, está sem resumo.
func (c *Carreiras) Falta(ano int) bool {
	for a := base.PrimeiraTemporada; a < ano; a++ {
		if !c.Anos[a] {
			return true
		}
	}
	return false
}

// GravarResumo cria o resumo de uma temporada; roda ao construir ou atualizar a base.
func GravarResumo(pasta string, ano int) error {
	t, err := carregar(filepath.Join(pasta, itoa(ano)), ano)
	if err != nil {
		return err
	}
	return base.Gravar(arquivoResumo(pasta, ano), resumir(t, ""))
}

func (a *Acervo) Carreiras() *Carreiras {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.carr != nil {
		return a.carr
	}
	c := &Carreiras{PID: map[int64][]*ResumoAno{}, Nasc: map[int64]string{}, Draft: map[int64]base.Escolha{}, Anos: map[int]bool{}}
	anos := append(a.Instaladas(), base.ComArquivo(a.Pasta, "resumo.parquet")...)
	slices.Sort(anos)
	for _, ano := range slices.Compact(anos) {
		v, err := base.Ler[ResumoAno](arquivoResumo(a.Pasta, ano))
		if err != nil {
			if GravarResumo(a.Pasta, ano) == nil {
				v, _ = base.Ler[ResumoAno](arquivoResumo(a.Pasta, ano))
			}
		}
		c.Todas = append(c.Todas, v...)
		c.Anos[ano] = len(v) > 0
		dr, _ := base.Ler[base.Escolha](filepath.Join(a.Pasta, itoa(ano), "draft.parquet"))
		for _, e := range dr {
			if e.PID != 0 {
				c.Draft[e.PID] = e
			}
		}
	}
	for i := range c.Todas {
		r := &c.Todas[i]
		c.PID[r.PID] = append(c.PID[r.PID], r)
		if r.Nasc != "" {
			c.Nasc[r.PID] = r.Nasc
		}
	}
	c.anuais = map[int64][]Anual{}
	for pid := range c.PID {
		c.anuais[pid] = c.montar(pid)
	}
	a.carr = c
	return c
}

// Anual consolida uma temporada regular (as equipes são somadas, sem contar
// uma linha de total da fonte).
type Anual struct {
	Ano   int
	PID   int64
	Nome  string
	Pos   string
	Idade int
	S     Soma
}

func (c *Carreiras) Anuais(pid int64, ateAno int) []Anual {
	v := c.anuais[pid]
	return v[:sort.Search(len(v), func(i int) bool { return v[i].Ano > ateAno })]
}

func (c *Carreiras) montar(pid int64) []Anual {
	var out []Anual
	for _, r := range c.PID[pid] {
		if r.Fase != base.Regular {
			continue
		}
		if n := len(out); n > 0 && out[n-1].Ano == int(r.Ano) {
			out[n-1].S.Somar(r.Soma())
			continue
		}
		out = append(out, Anual{int(r.Ano), pid, r.Nome, r.Pos, c.IdadeEm(pid, int(r.Ano)), r.Soma()})
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Ano < out[b].Ano })
	return out
}

// IdadeEm usa 1º de fevereiro da temporada, convenção comum nas estatísticas da liga.
func (c *Carreiras) IdadeEm(pid int64, ano int) int {
	return Idade(c.Nasc[pid], itoa(ano+1)+"-02-01")
}

func p36(s *Soma) []float64 {
	k := Div(36*60, s.Seg)
	return []float64{s.PTS * k, (s.ORB + s.DRB) * k, s.AST * k, s.STL * k, s.BLK * k, s.TOV * k, s.FG3A * k, TS(s.PTS, s.FGA, s.FTA), s.Seg / 60 / float64(s.J)}
}

var nomesP36 = []string{"pts", "reb", "ast", "stl", "blk", "tov", "fg3a", "ts", "min"}

type Comparavel struct {
	PID   int64          `json:"pid"`
	Nome  string         `json:"nome"`
	Ano   int            `json:"ano"`
	Idade int            `json:"idade"`
	Dist  any            `json:"dist"`
	V     map[string]any `json:"v"`
	Anos  int            `json:"anosSeguintes"`
}

type FaixaProj struct {
	Ano    int            `json:"ano"`
	Idade  int            `json:"idade"`
	N      int            `json:"n"`
	Ativos int            `json:"ativos"`
	Observ int            `json:"observaveis"`
	NaLiga any            `json:"naLiga"`
	P10    map[string]any `json:"p10"`
	P50    map[string]any `json:"p50"`
	P90    map[string]any `json:"p90"`
}

type Trajetoria struct {
	Historico []map[string]any `json:"historico"`
	Comps     []Comparavel     `json:"comparaveis"`
	Proj      []FaixaProj      `json:"projecao"`
	Metodo    string           `json:"metodo"`
	Aviso     string           `json:"aviso"`
}

// Trajetoria busca até 30 temporadas de outros atletas com a mesma idade (±1) e
// posição ampla, e segue o que aconteceu com eles até a temporada de corte.
func (a *Acervo) Trajetoria(pid int64, ano int, minMin float64) Trajetoria {
	c := a.Carreiras()
	tr := Trajetoria{Historico: []map[string]any{}, Comps: []Comparavel{}, Proj: []FaixaProj{},
		Metodo: "Distância padronizada em PTS, REB, AST, STL, BLK, TOV e 3PA por 36 min, TS% e minutos por jogo; mesma posição ampla e idade com diferença de até 1 ano; mínimo de 500 minutos. A projeção soma à marca atual a variação observada em cada semelhante, sem usar temporadas posteriores à escolhida."}
	hist := c.Anuais(pid, ano)
	for _, h := range hist {
		v := map[string]any{"ano": h.Ano, "idade": h.Idade, "j": h.S.J}
		for i, x := range p36(&h.S) {
			v[nomesP36[i]] = Num(x)
		}
		tr.Historico = append(tr.Historico, v)
	}
	if len(hist) == 0 || hist[len(hist)-1].Ano != ano {
		tr.Aviso = "O atleta não atuou nesta temporada regular."
		return tr
	}
	eu := hist[len(hist)-1]
	if eu.S.Seg < minMin*60 {
		tr.Aviso = "Amostra abaixo do mínimo de minutos: trate os semelhantes como indicação fraca."
	}
	type item struct {
		an Anual
		v  []float64
		d  float64
	}
	var pool []item
	for p := range c.PID {
		if p == pid {
			continue
		}
		for _, x := range c.Anuais(p, ano-1) { // só quem já tem ao menos uma temporada seguinte possível
			if x.S.Seg >= 500*60 && x.Idade > 0 && abs(x.Idade-eu.Idade) <= 1 && x.Pos == eu.Pos {
				pool = append(pool, item{an: x, v: p36(&x.S)})
			}
		}
	}
	if len(pool) == 0 {
		tr.Aviso = "Não há semelhantes observáveis para esta idade e posição."
		return tr
	}
	mv := p36(&eu.S)
	peso := []float64{1.5, 1, 1.3, .5, .7, .5, 1, 1, 1.3}
	for q := range mv {
		var s, s2 float64
		for _, x := range pool {
			s += x.v[q]
			s2 += x.v[q] * x.v[q]
		}
		n := float64(len(pool))
		dp := math.Sqrt(math.Max(1e-9, s2/n-s*s/n/n))
		for i := range pool {
			z := (pool[i].v[q] - mv[q]) / dp
			pool[i].d += peso[q] * z * z
		}
	}
	sort.Slice(pool, func(a, b int) bool {
		if pool[a].d != pool[b].d {
			return pool[a].d < pool[b].d
		}
		return pool[a].an.PID < pool[b].an.PID
	})
	ja := map[int64]bool{}
	var esc []item
	for _, x := range pool {
		if !ja[x.an.PID] {
			ja[x.an.PID] = true
			esc = append(esc, x)
		}
		if len(esc) == 30 {
			break
		}
	}
	for _, x := range esc {
		v := map[string]any{}
		for i, y := range x.v {
			v[nomesP36[i]] = Num(y)
		}
		n := 0
		for _, y := range c.Anuais(x.an.PID, ano) {
			if y.Ano > x.an.Ano {
				n++
			}
		}
		tr.Comps = append(tr.Comps, Comparavel{x.an.PID, x.an.Nome, x.an.Ano, x.an.Idade, Num(math.Sqrt(x.d / 9)), v, n})
	}
	for h := 1; h <= 5; h++ {
		f := FaixaProj{Ano: ano + h, Idade: eu.Idade + h, P10: map[string]any{}, P50: map[string]any{}, P90: map[string]any{}}
		dl := make([][]float64, len(mv))
		for _, x := range esc {
			if x.an.Ano+h > ano {
				continue // ainda não observável na data escolhida
			}
			f.Observ++
			for _, y := range c.Anuais(x.an.PID, ano) {
				if y.Ano == x.an.Ano+h {
					f.Ativos++
					if y.S.Seg >= 200*60 {
						f.N++
						w := p36(&y.S)
						for q := range w {
							dl[q] = append(dl[q], mv[q]+w[q]-x.v[q])
						}
					}
				}
			}
		}
		f.NaLiga = Num(100 * Div(float64(f.Ativos), float64(f.Observ)))
		for q, n := range nomesP36 {
			sort.Float64s(dl[q])
			lim := func(x float64) any { return Num(math.Max(0, x)) }
			if len(dl[q]) >= 5 {
				f.P10[n], f.P50[n], f.P90[n] = lim(Quantil(dl[q], .1)), lim(Quantil(dl[q], .5)), lim(Quantil(dl[q], .9))
			}
		}
		tr.Proj = append(tr.Proj, f)
	}
	return tr
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// Eras padroniza indicadores pela média e pelo desvio dos elegíveis de cada temporada.
type EraLinha struct {
	PID  int64  `json:"pid"`
	Nome string `json:"nome"`
	Ano  int    `json:"ano"`
	Z    any    `json:"z"`
	V    any    `json:"valor"`
	Med  any    `json:"media"`
	DP   any    `json:"dp"`
	N    int    `json:"n"`
}

// MetricasEras são os indicadores que metricaAnual sabe calcular.
var MetricasEras = []string{"pts", "reb", "ast", "stl", "blk", "fg3m", "ts", "fg3p", "gs"}

func metricaAnual(s *Soma, m string) float64 {
	k := Div(36*60, s.Seg)
	switch m {
	case "ts":
		return TS(s.PTS, s.FGA, s.FTA)
	case "gs":
		return GameScore(s) * k
	case "fg3p":
		if s.FG3A < 82 {
			return math.NaN()
		}
		return 100 * Div(s.FG3M, s.FG3A)
	case "reb":
		return (s.ORB + s.DRB) * k
	case "ast":
		return s.AST * k
	case "stl":
		return s.STL * k
	case "blk":
		return s.BLK * k
	case "fg3m":
		return s.FG3M * k
	}
	return s.PTS * k
}

func (a *Acervo) Eras(met string, minMin float64, ate int) []EraLinha {
	c := a.Carreiras()
	por := map[int][]Anual{}
	for p := range c.PID {
		for _, x := range c.Anuais(p, ate) {
			if x.S.Seg >= minMin*60 && !math.IsNaN(metricaAnual(&x.S, met)) {
				por[x.Ano] = append(por[x.Ano], x)
			}
		}
	}
	var out []EraLinha
	for ano, v := range por {
		s, s2 := 0., 0.
		for _, x := range v {
			y := metricaAnual(&x.S, met)
			s += y
			s2 += y * y
		}
		n := float64(len(v))
		m := s / n
		dp := math.Sqrt(math.Max(0, s2/n-m*m))
		for _, x := range v {
			y := metricaAnual(&x.S, met)
			out = append(out, EraLinha{x.PID, x.Nome, ano, Num(Div(y-m, dp)), Num(y), Num(m), Num(dp), len(v)})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if f64(out[i].Z) != f64(out[j].Z) {
			return f64(out[i].Z) > f64(out[j].Z)
		}
		return out[i].PID < out[j].PID
	})
	return out[:min(200, len(out))]
}

type Recorde struct {
	PID   int64  `json:"pid"`
	Nome  string `json:"nome"`
	Ano   int    `json:"ano"`
	Anos  int    `json:"anos"`
	J     int    `json:"j"`
	Min   any    `json:"min"`
	Valor any    `json:"valor"`
}

// Recordes ranqueia temporadas ou carreiras desde 1996–97.
func (a *Acervo) Recordes(met, modo, escopo, fase string, minMin float64, ate int) []Recorde {
	c := a.Carreiras()
	type ch struct {
		p int64
		a int
	}
	m := map[ch]*Soma{}
	nome := map[int64]string{}
	anos := map[int64]map[int]bool{}
	for i := range c.Todas {
		r := &c.Todas[i]
		if r.Fase != fase || int(r.Ano) > ate {
			continue
		}
		k := ch{r.PID, int(r.Ano)}
		if escopo == "carreira" {
			k.a = 0
		}
		if m[k] == nil {
			m[k] = &Soma{}
		}
		m[k].Somar(r.Soma())
		nome[r.PID] = r.Nome
		if anos[r.PID] == nil {
			anos[r.PID] = map[int]bool{}
		}
		anos[r.PID][int(r.Ano)] = true
	}
	out := []Recorde{}
	for k, s := range m {
		if s.Seg < minMin*60 {
			continue
		}
		x := map[string]float64{"pts": s.PTS, "reb": s.ORB + s.DRB, "ast": s.AST, "stl": s.STL, "blk": s.BLK, "fg3m": s.FG3M, "ftm": s.FTM, "td": float64(s.TD), "dd": float64(s.DD), "min": s.Seg / 60, "tov": s.TOV, "pm": s.PM}[met]
		switch met {
		case "ts":
			x = TS(s.PTS, s.FGA, s.FTA)
		case "fg3":
			if s.FG3A < 100 {
				continue
			}
			x = 100 * Div(s.FG3M, s.FG3A)
		default:
			if modo == "jogo" {
				x /= float64(s.J)
			} else if modo == "p36" {
				x *= 36 * 60 / s.Seg
			}
		}
		out = append(out, Recorde{k.p, nome[k.p], k.a, len(anos[k.p]), s.J, Num(s.Seg / 60), Num(x)})
	}
	sort.Slice(out, func(i, j int) bool {
		if f64(out[i].Valor) != f64(out[j].Valor) {
			return f64(out[i].Valor) > f64(out[j].Valor)
		}
		return out[i].PID < out[j].PID
	})
	return out[:min(100, len(out))]
}

// Campeoes lê o vencedor da final e os finalistas de cada conferência nos jogos.
type Campeao struct {
	Ano    int    `json:"ano"`
	Time   string `json:"time"`
	TimeID int64  `json:"timeId"`
	Vice   string `json:"vice"`
	ViceID int64  `json:"viceId"`
	Placar string `json:"placar"`
	Leste  string `json:"leste"`
	Oeste  string `json:"oeste"`
}

// finais devolve os jogos da série final. O código do jogo traz a rodada
// (004AA00RSJ: R é a rodada, 4 é a final), menos nas temporadas até 2000–01. Nelas,
// a final é a série do último jogo dos playoffs, e só ela junta as duas conferências.
func finais(js []base.Jogo, e map[int64]base.Equipe) []base.Jogo {
	var v, po []base.Jogo
	for _, j := range js {
		if j.Fase == base.Playoff && j.Final {
			po = append(po, j)
			if j.ID[7] == '4' {
				v = append(v, j)
			}
		}
	}
	if len(v) > 0 || len(po) == 0 {
		return v
	}
	u := slices.MaxFunc(po, func(a, b base.Jogo) int { return cmp.Or(cmp.Compare(a.Data, b.Data), cmp.Compare(a.ID, b.ID)) })
	if e[u.Casa].Conf == "" || e[u.Casa].Conf == e[u.Fora].Conf {
		return nil
	}
	return slices.DeleteFunc(po, func(j base.Jogo) bool {
		return !(j.Casa == u.Casa && j.Fora == u.Fora || j.Casa == u.Fora && j.Fora == u.Casa)
	})
}

func (a *Acervo) Campeoes(corte string) []Campeao {
	var out []Campeao
	for _, ano := range slices.Backward(base.ComArquivo(a.Pasta, "jogos.parquet")) {
		p := filepath.Join(a.Pasta, itoa(ano))
		js, err := base.Ler[base.Jogo](filepath.Join(p, "jogos.parquet"))
		if err != nil {
			continue
		}
		eqs, _ := base.Ler[base.Equipe](filepath.Join(p, "equipes.parquet"))
		e := map[int64]base.Equipe{}
		for _, x := range eqs {
			e[x.ID] = x
		}
		v := map[int64]int{}
		ult := ""
		for _, j := range finais(js, e) {
			if j.PC > j.PF {
				v[j.Casa]++
				v[j.Fora] += 0
			} else {
				v[j.Fora]++
				v[j.Casa] += 0
			}
			ult = max(ult, j.Data)
		}
		var c, vi int64
		for id, n := range v {
			if n == 4 {
				c = id
			} else {
				vi = id
			}
		}
		if c == 0 || (corte != "" && ult > corte) {
			continue
		}
		x := Campeao{Ano: ano, Time: e[c].Nome, TimeID: c, Vice: e[vi].Nome, ViceID: vi, Placar: itoa(v[c])[3:] + "–" + itoa(v[vi])[3:], Leste: e[c].Nome, Oeste: e[vi].Nome}
		if e[c].Conf == "West" {
			x.Leste, x.Oeste = x.Oeste, x.Leste
		}
		out = append(out, x)
	}
	return out
}
