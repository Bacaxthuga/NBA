// Package franquia simula universos fictícios. Os atletas partem de uma
// temporada real, mas nada aqui volta para a base de dados reais.
package franquia

import (
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"sort"
)

type Atleta struct {
	ID       int64   `json:"id"`
	Nome     string  `json:"nome"`
	Pos      string  `json:"pos"`
	Idade    int     `json:"idade"`
	OVR      float64 `json:"ovr"`
	Pot      float64 `json:"pot"`
	Time     int64   `json:"time"`    // 0 = livre
	Salario  float64 `json:"salario"` // milhões fictícios
	Contrato int     `json:"contrato"`
	Lesao    int     `json:"lesao"` // jogos fora
	Ficticio bool    `json:"ficticio"`
	Pts      float64 `json:"pts"`
	J        int     `json:"j"`
}

type Time struct {
	ID    int64  `json:"id"`
	Sigla string `json:"sigla"`
	Nome  string `json:"nome"`
	V     int    `json:"v"`
	D     int    `json:"d"`
}

type Jogo struct {
	Casa int64 `json:"c"`
	Fora int64 `json:"f"`
	PC   int   `json:"pc"`
	PF   int   `json:"pf"`
	Ok   bool  `json:"ok"`
}

type Serie struct {
	Rodada int   `json:"rodada"`
	A      int64 `json:"a"`
	B      int64 `json:"b"`
	VA     int   `json:"va"`
	VB     int   `json:"vb"`
}

type Campeao struct {
	Ano   int    `json:"ano"`
	Time  string `json:"time"`
	Vice  string `json:"vice"`
	MVP   string `json:"mvp"`
	Minha string `json:"minha"`
}

type Universo struct {
	ID        string    `json:"id"`
	Nome      string    `json:"nome"`
	Meu       int64     `json:"meu"`
	AnoIni    int       `json:"anoIni"`
	Ano       int       `json:"ano"`
	Fase      string    `json:"fase"` // regular, playoffs, draft
	Rodada    int       `json:"rodada"`
	Semente   uint64    `json:"semente"`
	Passos    uint64    `json:"passos"`
	Times     []*Time   `json:"times"`
	Atletas   []*Atleta `json:"atletas"`
	Jogos     [][]Jogo  `json:"jogos"`
	Series    []Serie   `json:"series"`
	Classe    []*Atleta `json:"classe"`
	Ordem     []int64   `json:"ordem"`
	Historico []Campeao `json:"historico"`
	Diario    []string  `json:"diario"`
	ProxID    int64     `json:"proxId"`
	Regras    string    `json:"regras"`
}

const Teto = 160.0
const regras = "Regras simplificadas: 82 jogos por equipe, 16 classificados pela campanha geral, séries melhor de sete, teto fictício de 160 milhões com tolerância de 25% em trocas, elencos de até 15. Não reproduz o acordo coletivo da NBA."

func (u *Universo) rng() *rand.Rand {
	u.Passos++
	return rand.New(rand.NewPCG(u.Semente, u.Passos))
}

func Novo(id, nome string, ano int, meu int64, times []*Time, ats []*Atleta, semente uint64) (*Universo, error) {
	if len(times) < 16 || len(times)%2 != 0 && len(times) != 29 {
		return nil, errors.New("número de equipes não suportado")
	}
	u := &Universo{ID: id, Nome: nome, Meu: meu, AnoIni: ano, Ano: ano, Semente: semente, Times: times, Atletas: ats, ProxID: -1, Regras: regras, Diario: []string{}, Historico: []Campeao{}}
	if u.time(meu) == nil {
		return nil, errors.New("equipe inexistente nesta temporada")
	}
	r := u.rng()
	for _, a := range ats {
		if a.Contrato == 0 {
			a.Contrato = 1 + r.IntN(4)
		}
		a.Salario = salario(a)
	}
	for _, t := range times { // elencos entre 10 e 15
		e := u.Elenco(t.ID)
		for i := 15; i < len(e); i++ {
			e[i].Time = 0
		}
		for n := len(e); n < 10; n++ {
			u.Atletas = append(u.Atletas, u.gerar(r, t.ID, 24, 58))
		}
	}
	u.iniciar(r)
	return u, nil
}

func salario(a *Atleta) float64 {
	return math.Round(math.Max(1.2, math.Pow(math.Max(0, a.OVR-55)/8.6, 2.15))*10) / 10
}

func (u *Universo) time(id int64) *Time {
	for _, t := range u.Times {
		if t.ID == id {
			return t
		}
	}
	return nil
}

func (u *Universo) Atleta(id int64) *Atleta {
	for _, a := range u.Atletas {
		if a.ID == id {
			return a
		}
	}
	return nil
}

func (u *Universo) Elenco(t int64) []*Atleta {
	var v []*Atleta
	for _, a := range u.Atletas {
		if a.Time == t {
			v = append(v, a)
		}
	}
	sort.Slice(v, func(i, j int) bool { return v[i].OVR > v[j].OVR || v[i].OVR == v[j].OVR && v[i].ID < v[j].ID })
	return v
}

func (u *Universo) Folha(t int64) (s float64) {
	for _, a := range u.Elenco(t) {
		s += a.Salario
	}
	return math.Round(s*10) / 10
}

var prenomes = []string{"Caio", "Davi", "Ícaro", "Luan", "Otto", "Ravi", "Tom", "Yuri", "Jonas", "Miles", "Andre", "Theo", "Noah", "Zeca", "Marlon", "Dante", "Eli", "Bento", "Kai", "Rui"}
var sobrenomes = []string{"Aroeira", "Brisa", "Calmon", "Dorneles", "Estrela", "Fontana", "Guará", "Hollis", "Itamar", "Jardim", "Kellan", "Lontra", "Montez", "Nogueira", "Orwell", "Pinhal", "Quartz", "Rocha", "Serrano", "Tavares"}

func (u *Universo) gerar(r *rand.Rand, time int64, idade int, media float64) *Atleta {
	u.ProxID--
	o := media + r.NormFloat64()*4
	a := &Atleta{ID: u.ProxID, Nome: prenomes[r.IntN(len(prenomes))] + " " + sobrenomes[r.IntN(len(sobrenomes))] + " (fictício)", Pos: []string{"G", "G", "F", "F", "C"}[r.IntN(5)],
		Idade: idade, OVR: math.Round(o*10) / 10, Time: time, Contrato: 1 + r.IntN(3), Ficticio: true}
	a.Pot = math.Min(98, a.OVR+math.Abs(r.NormFloat64())*9)
	a.Salario = salario(a)
	return a
}

// Calendario gera 82 jogos por equipe, 41 em casa: ida e volta contra todos e
// um jogo extra contra os vizinhos no sorteio.
func Calendario(ids []int64, r *rand.Rand) [][]Jogo {
	n := len(ids)
	v := append([]int64{}, ids...)
	r.Shuffle(n, func(i, j int) { v[i], v[j] = v[j], v[i] })
	var js []Jogo
	for i := range v {
		for j := range v {
			if i != j {
				js = append(js, Jogo{Casa: v[i], Fora: v[j]})
			}
		}
	}
	extra := (82 - 2*(n-1)) / 2
	for k := 1; k <= extra; k++ {
		for i := range v {
			js = append(js, Jogo{Casa: v[i], Fora: v[(i+k)%n]})
		}
	}
	r.Shuffle(len(js), func(i, j int) { js[i], js[j] = js[j], js[i] })
	var dias [][]Jogo
	for len(js) > 0 { // cada equipe joga no máximo uma vez por rodada
		uso := map[int64]bool{}
		var dia, resto []Jogo
		for _, j := range js {
			if uso[j.Casa] || uso[j.Fora] {
				resto = append(resto, j)
				continue
			}
			uso[j.Casa], uso[j.Fora] = true, true
			dia = append(dia, j)
		}
		dias = append(dias, dia)
		js = resto
	}
	return dias
}

func (u *Universo) iniciar(r *rand.Rand) {
	var ids []int64
	for _, t := range u.Times {
		t.V, t.D = 0, 0
		ids = append(ids, t.ID)
	}
	for _, a := range u.Atletas {
		a.Pts, a.J, a.Lesao = 0, 0, 0
	}
	u.Jogos, u.Rodada, u.Fase, u.Series, u.Classe, u.Ordem = Calendario(ids, r), 0, "regular", []Serie{}, []*Atleta{}, []int64{}
}

var minutos = []float64{35, 34, 32, 31, 28, 24, 20, 16, 12, 8}

func (u *Universo) forca(t int64) (float64, []*Atleta) {
	var d []*Atleta
	for _, a := range u.Elenco(t) {
		if a.Lesao == 0 && len(d) < 10 {
			d = append(d, a)
		}
	}
	s, m := 0., 0.
	for i, x := range minutos {
		o := 45.
		if i < len(d) {
			o = d[i].OVR
		}
		s += o * x
		m += x
	}
	return s / m, d
}

func (u *Universo) jogar(r *rand.Rand, c, f int64) (int, int) {
	fc, ec := u.forca(c)
	ff, ef := u.forca(f)
	dif := (fc-ff)*1.35 + 2.2 + r.NormFloat64()*12
	tot := 226 + r.NormFloat64()*15
	a, b := int(math.Round((tot+dif)/2)), int(math.Round((tot-dif)/2))
	for a == b {
		a += r.IntN(12)
		b += r.IntN(12)
	}
	for _, x := range []struct {
		e []*Atleta
		p int
	}{{ec, a}, {ef, b}} {
		w := 0.
		for i, y := range x.e {
			w += minutos[i] * math.Pow(y.OVR/70, 3)
		}
		for i, y := range x.e {
			y.J++
			y.Pts += float64(x.p) * minutos[i] * math.Pow(y.OVR/70, 3) / w
			if r.Float64() < .0022 {
				y.Lesao = 3 + r.IntN(25)
			}
		}
	}
	for _, y := range u.Atletas {
		if y.Lesao > 0 && (y.Time == c || y.Time == f) {
			y.Lesao--
		}
	}
	return a, b
}

func (u *Universo) Class() []*Time {
	v := append([]*Time{}, u.Times...)
	sort.SliceStable(v, func(i, j int) bool { return v[i].V > v[j].V || v[i].V == v[j].V && v[i].ID < v[j].ID })
	return v
}

func (u *Universo) anotar(f string, a ...any) {
	u.Diario = append([]string{fmt.Sprintf(f, a...)}, u.Diario...)
	if len(u.Diario) > 80 {
		u.Diario = u.Diario[:80]
	}
}

// Avancar simula rodadas da temporada regular, ou uma rodada dos playoffs.
func (u *Universo) Avancar(rodadas int) error {
	r := u.rng()
	switch u.Fase {
	case "regular":
		for k := 0; k < rodadas && u.Rodada < len(u.Jogos); k++ {
			d := u.Jogos[u.Rodada]
			for i := range d {
				j := &d[i]
				j.PC, j.PF = u.jogar(r, j.Casa, j.Fora)
				j.Ok = true
				c, f := u.time(j.Casa), u.time(j.Fora)
				if j.PC > j.PF {
					c.V++
					f.D++
				} else {
					f.V++
					c.D++
				}
			}
			u.Rodada++
		}
		if u.Rodada == len(u.Jogos) {
			u.Fase = "playoffs"
			c := u.Class()
			for _, p := range [][2]int{{0, 15}, {7, 8}, {3, 12}, {4, 11}, {1, 14}, {6, 9}, {2, 13}, {5, 10}} {
				u.Series = append(u.Series, Serie{Rodada: 1, A: c[p[0]].ID, B: c[p[1]].ID})
			}
			u.anotar("%d: a temporada regular terminou. %s teve a melhor campanha (%d–%d).", u.Ano+1, c[0].Nome, c[0].V, c[0].D)
		}
	case "playoffs":
		rod := u.Series[len(u.Series)-1].Rodada
		var v []int64
		for i := range u.Series {
			s := &u.Series[i]
			if s.Rodada != rod {
				continue
			}
			for g := 0; s.VA < 4 && s.VB < 4; g++ {
				c, f := s.A, s.B
				if g == 2 || g == 3 || g == 5 {
					c, f = f, c
				}
				x, y := u.jogar(r, c, f)
				if (x > y) == (c == s.A) {
					s.VA++
				} else {
					s.VB++
				}
			}
			if s.VA == 4 {
				v = append(v, s.A)
			} else {
				v = append(v, s.B)
			}
		}
		if len(v) == 1 {
			return u.encerrar(r, v[0])
		}
		camp := map[int64]int{}
		for i, t := range u.Class() {
			camp[t.ID] = i
		}
		for i := 0; i < len(v); i += 2 {
			a, b := v[i], v[i+1]
			if camp[b] < camp[a] {
				a, b = b, a
			}
			u.Series = append(u.Series, Serie{Rodada: rod + 1, A: a, B: b})
		}
	case "draft":
		return errors.New("conclua o draft para iniciar a próxima temporada")
	}
	return nil
}

func (u *Universo) encerrar(r *rand.Rand, camp int64) error {
	s := u.Series[len(u.Series)-1]
	vice := s.A
	if vice == camp {
		vice = s.B
	}
	var mvp *Atleta
	mv := 0.
	for _, a := range u.Atletas {
		if t := u.time(a.Time); t != nil && a.J > 50 {
			if v := a.Pts/float64(a.J) + float64(t.V)*.25 + a.OVR*.3; v > mv {
				mvp, mv = a, v
			}
		}
	}
	c := Campeao{Ano: u.Ano, Time: u.time(camp).Nome, Vice: u.time(vice).Nome, Minha: fmt.Sprintf("%d–%d", u.time(u.Meu).V, u.time(u.Meu).D)}
	if mvp != nil {
		c.MVP = mvp.Nome
	}
	u.Historico = append(u.Historico, c)
	u.anotar("%d: %s é campeão.", u.Ano+1, c.Time)
	cl := u.Class()
	for i := len(cl) - 1; i >= 0; i-- {
		u.Ordem = append(u.Ordem, cl[i].ID)
	}
	for i := 0; i < len(u.Ordem); i++ {
		u.Classe = append(u.Classe, u.gerar(r, 0, 19+r.IntN(4), 67-float64(i)*.28))
	}
	sort.Slice(u.Classe, func(i, j int) bool { return u.Classe[i].OVR+u.Classe[i].Pot > u.Classe[j].OVR+u.Classe[j].Pot })
	u.Fase = "draft"
	return nil
}

// Draftar faz a escolha do usuário; as demais seguem a melhor nota disponível.
func (u *Universo) Draftar(id int64) error {
	if u.Fase != "draft" {
		return errors.New("o draft só abre depois da final")
	}
	r := u.rng()
	for _, t := range u.Ordem {
		k := 0
		if t == u.Meu {
			k = -1
			for i, a := range u.Classe {
				if a.ID == id {
					k = i
				}
			}
			if k < 0 { // escolhido antes por outra equipe
				k = 0
				u.anotar("O prospecto que você queria saiu antes da sua vez.")
			}
		}
		a := u.Classe[k]
		u.Classe = append(u.Classe[:k:k], u.Classe[k+1:]...)
		a.Time, a.Contrato = t, 4
		u.Atletas = append(u.Atletas, a)
		if t == u.Meu {
			u.anotar("Você escolheu %s (%.0f).", a.Nome, a.OVR)
		}
	}
	// Envelhecimento, contratos e aposentadorias.
	var fica []*Atleta
	for _, a := range u.Atletas {
		a.Idade++
		d := 0.
		switch {
		case a.Idade <= 25:
			d = math.Max(0, a.Pot-a.OVR)*.28 + r.NormFloat64()*1.4
		case a.Idade <= 30:
			d = r.NormFloat64() * 1.3
		default:
			d = -.55*float64(a.Idade-30) + r.NormFloat64()*1.3
		}
		a.OVR = math.Round(math.Max(40, math.Min(99, a.OVR+d))*10) / 10
		a.Contrato--
		if a.Idade >= 41 || a.Idade >= 35 && a.OVR < 60 {
			continue
		}
		if a.Contrato <= 0 {
			if a.Time == u.Meu {
				u.anotar("O contrato de %s terminou.", a.Nome)
			}
			a.Contrato, a.Salario = 1+r.IntN(4), salario(a)
			if a.Time == u.Meu || r.Float64() < .35 {
				a.Time = 0
			}
		}
		fica = append(fica, a)
	}
	u.Atletas = fica
	u.completar(r)
	u.Ano++
	u.iniciar(r)
	u.anotar("Começa a temporada %d–%02d.", u.Ano, (u.Ano+1)%100)
	return nil
}

func (u *Universo) completar(r *rand.Rand) {
	livres := u.Elenco(0)
	for _, t := range u.Times {
		e := u.Elenco(t.ID)
		if t.ID != u.Meu {
			for i := 15; i < len(e); i++ {
				e[i].Time = 0
			}
		}
		alvo := 13
		if t.ID == u.Meu {
			alvo = 10
		}
		for n := len(e); n < alvo; n++ {
			if len(livres) > 0 && t.ID != u.Meu {
				livres[0].Time = t.ID
				livres = livres[1:]
			} else {
				u.Atletas = append(u.Atletas, u.gerar(r, t.ID, 23, 56))
			}
		}
	}
	// limita a lista de livres
	l := u.Elenco(0)
	fora := map[*Atleta]bool{}
	for i := 120; i < len(l); i++ {
		fora[l[i]] = true
	}
	var v []*Atleta
	for _, a := range u.Atletas {
		if !fora[a] {
			v = append(v, a)
		}
	}
	u.Atletas = v
}

func valor(a *Atleta) float64 {
	return math.Pow(math.Max(0, a.OVR-50), 2.2) * (1 + math.Max(-.5, float64(27-a.Idade)*.04)) * (1 + math.Max(0, a.Pot-a.OVR)*.02)
}

// Trocar só acontece se couber no elenco e no teto e se o outro lado aceitar.
func (u *Universo) Trocar(outro int64, dou, recebo []int64) error {
	if u.Fase == "playoffs" {
		return errors.New("trocas ficam fechadas nos playoffs")
	}
	if len(dou) == 0 || len(recebo) == 0 || outro == u.Meu || u.time(outro) == nil {
		return errors.New("escolha outra equipe e ao menos um atleta de cada lado")
	}
	vd, vr, sd, sr := 0., 0., 0., 0.
	for _, id := range dou {
		a := u.Atleta(id)
		if a == nil || a.Time != u.Meu {
			return errors.New("um dos atletas não é mais da sua equipe")
		}
		vd += valor(a)
		sd += a.Salario
	}
	for _, id := range recebo {
		a := u.Atleta(id)
		if a == nil || a.Time != outro {
			return errors.New("um dos atletas não é mais da outra equipe")
		}
		vr += valor(a)
		sr += a.Salario
	}
	if n := len(u.Elenco(u.Meu)) - len(dou) + len(recebo); n > 15 || n < 8 {
		return fmt.Errorf("seu elenco ficaria com %d atletas; o limite é de 8 a 15", n)
	}
	if n := len(u.Elenco(outro)) + len(dou) - len(recebo); n > 15 || n < 8 {
		return errors.New("o elenco da outra equipe ficaria fora do limite")
	}
	if f := u.Folha(u.Meu) - sd + sr; f > Teto && sr > sd*1.25+.1 {
		return fmt.Errorf("acima do teto, os salários recebidos podem ser no máximo 25%% maiores que os enviados")
	}
	if vd < vr*.95 {
		return errors.New("a outra equipe recusou: a proposta vale menos do que o pacote dela")
	}
	for _, id := range dou {
		u.Atleta(id).Time = outro
	}
	for _, id := range recebo {
		u.Atleta(id).Time = u.Meu
	}
	u.anotar("Troca concluída com %s.", u.time(outro).Nome)
	return nil
}

func (u *Universo) Contratar(id int64) error {
	a := u.Atleta(id)
	if a == nil || a.Time != 0 {
		return errors.New("este atleta não está livre")
	}
	if u.Fase == "playoffs" {
		return errors.New("contratações ficam fechadas nos playoffs")
	}
	if len(u.Elenco(u.Meu)) >= 15 {
		return errors.New("seu elenco já tem 15 atletas; dispense alguém antes")
	}
	if a.Salario > 2 && u.Folha(u.Meu)+a.Salario > Teto {
		return fmt.Errorf("a contratação passaria do teto de %.0f milhões", Teto)
	}
	a.Time = u.Meu
	u.anotar("Você contratou %s.", a.Nome)
	return nil
}

func (u *Universo) Dispensar(id int64) error {
	a := u.Atleta(id)
	if a == nil || a.Time != u.Meu {
		return errors.New("este atleta não é da sua equipe")
	}
	if len(u.Elenco(u.Meu)) <= 8 {
		return errors.New("o elenco mínimo é de 8 atletas")
	}
	a.Time = 0
	u.anotar("Você dispensou %s.", a.Nome)
	return nil
}
