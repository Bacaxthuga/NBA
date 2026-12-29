// Package motor concentra os cálculos do Quadra NBA. Todas as telas, o Studio
// e os relatórios usam estas funções, para que o mesmo número tenha uma só origem.
package motor

import (
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"sync"
	"time"

	"quadranba/internal/base"
)

// Temporada mantém em memória as tabelas de uma temporada e seus índices.
type Temporada struct {
	Ano       int
	Manifesto base.Manifesto
	Jogos     []base.Jogo
	JogoIdx   map[string]*base.Jogo
	Atu       []base.Atuacao
	AtuJogo   map[string][]*base.Atuacao
	AtuPID    map[int64][]*base.Atuacao
	Cad       map[int64]*base.Jogador
	Eq        map[int64]*base.Equipe
	Imp       []base.Impacto
	Les       []base.Lesao
	Ofi       []base.Oficial
	Tec       []base.Tecnico
	Draft     []base.Escolha
	AllStar   string // último dia de jogos antes da pausa; vazio se não houve

	pasta   string
	mu      sync.Mutex
	arr     []base.Arremesso
	pos     []base.Posse
	lanJogo map[string][2]int // onde cada jogo começa e termina em lances.parquet
	conf    []base.Confronto
	avan    *avancado
	posJogo map[string][]*base.Posse
	cache   map[string]any
	ordem   []string
}

func carregar(pasta string, ano int) (*Temporada, error) {
	t := &Temporada{Ano: ano, pasta: pasta, JogoIdx: map[string]*base.Jogo{}, AtuJogo: map[string][]*base.Atuacao{},
		AtuPID: map[int64][]*base.Atuacao{}, Cad: map[int64]*base.Jogador{}, Eq: map[int64]*base.Equipe{}, cache: map[string]any{}}
	var err error
	if t.Manifesto, err = base.LerManifesto(pasta); err != nil {
		return nil, fmt.Errorf("a temporada %s não está instalada", base.NomeTemporada(ano))
	}
	p := func(n string) string { return filepath.Join(pasta, n+".parquet") }
	if t.Jogos, err = base.Ler[base.Jogo](p("jogos")); err != nil {
		return nil, err
	}
	if t.Atu, err = base.Ler[base.Atuacao](p("atuacoes")); err != nil {
		return nil, err
	}
	cad, err := base.Ler[base.Jogador](p("jogadores"))
	if err != nil {
		return nil, err
	}
	eqs, err := base.Ler[base.Equipe](p("equipes"))
	if err != nil {
		return nil, err
	}
	t.Imp, _ = base.Ler[base.Impacto](p("impacto"))
	t.Les, _ = base.Ler[base.Lesao](p("lesoes"))
	t.Ofi, _ = base.Ler[base.Oficial](p("arbitros"))
	t.Tec, _ = base.Ler[base.Tecnico](p("tecnicos"))
	t.Draft, _ = base.Ler[base.Escolha](p("draft"))
	for i := range cad {
		t.Cad[cad[i].PID] = &cad[i]
	}
	for i := range eqs {
		if eqs[i].Conf != "" {
			t.Eq[eqs[i].ID] = &eqs[i]
		}
	}
	for i := range t.Jogos {
		t.JogoIdx[t.Jogos[i].ID] = &t.Jogos[i]
	}
	for i := range t.Atu {
		a := &t.Atu[i]
		t.AtuJogo[a.Jogo] = append(t.AtuJogo[a.Jogo], a)
		t.AtuPID[a.PID] = append(t.AtuPID[a.PID], a)
	}
	for _, as := range t.AtuPID {
		sort.SliceStable(as, func(x, y int) bool {
			a, b := t.JogoIdx[as[x].Jogo], t.JogoIdx[as[y].Jogo]
			if a.Data != b.Data {
				return a.Data < b.Data
			}
			return a.ID < b.ID
		})
	}
	t.AllStar = pausaAllStar(t.Jogos, ano)
	return t, nil
}

// pausaAllStar encontra a maior interrupção da temporada regular entre 1º de
// fevereiro e 20 de março. Exige ao menos três dias sem jogos.
func pausaAllStar(js []base.Jogo, ano int) string {
	dias := map[string]bool{}
	for i := range js {
		if js[i].Fase == base.Regular {
			dias[js[i].Data] = true
		}
	}
	var ds []string
	for d := range dias {
		if d >= fmt.Sprintf("%d-01-31", ano+1) && d <= fmt.Sprintf("%d-03-20", ano+1) {
			ds = append(ds, d)
		}
	}
	sort.Strings(ds)
	melhor, ult := 3, ""
	for i := 1; i < len(ds); i++ {
		if g := Dias(ds[i-1], ds[i]); g > melhor {
			melhor, ult = g, ds[i-1]
		}
	}
	return ult
}

func (t *Temporada) Arremessos() ([]base.Arremesso, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.arr == nil {
		v, err := base.Ler[base.Arremesso](filepath.Join(t.pasta, "arremessos.parquet"))
		if err != nil {
			return nil, err
		}
		t.arr = v
	}
	return t.arr, nil
}

func (t *Temporada) Posses() ([]base.Posse, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.pos == nil {
		v, err := base.Ler[base.Posse](filepath.Join(t.pasta, "posses.parquet"))
		if err != nil {
			return nil, err
		}
		t.pos = v
		t.posJogo = map[string][]*base.Posse{}
		for i := range v {
			t.posJogo[v[i].Jogo] = append(t.posJogo[v[i].Jogo], &v[i])
		}
	}
	return t.pos, nil
}

func (t *Temporada) PossesDoJogo(id string) []*base.Posse {
	t.Posses()
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.posJogo[id]
}

// LancesDoJogo lê do arquivo só o trecho do jogo. O lance a lance da temporada
// inteira passa de 100 MB e quase nunca é usado de uma vez.
func (t *Temporada) LancesDoJogo(id string) ([]base.Lance, error) {
	p := filepath.Join(t.pasta, "lances.parquet")
	t.mu.Lock()
	if t.lanJogo == nil {
		v, err := base.Ler[struct {
			Jogo string `parquet:"jogo,dict"`
		}](p)
		if err != nil {
			t.mu.Unlock()
			return nil, err
		}
		t.lanJogo = map[string][2]int{}
		for i := range v {
			x, ok := t.lanJogo[v[i].Jogo]
			if !ok {
				x[0] = i
			}
			if ok && x[1] != i { // o jogo não está em um trecho só
				t.lanJogo = nil
				t.mu.Unlock()
				return nil, fmt.Errorf("lances.parquet está fora de ordem")
			}
			x[1] = i + 1
			t.lanJogo[v[i].Jogo] = x
		}
	}
	x, ok := t.lanJogo[id]
	t.mu.Unlock()
	if !ok {
		return nil, nil
	}
	return base.LerTrecho[base.Lance](p, x[0], x[1]-x[0])
}

// Lances lê a temporada inteira, sem guardar na memória.
func (t *Temporada) Lances() ([]base.Lance, error) {
	return base.Ler[base.Lance](filepath.Join(t.pasta, "lances.parquet"))
}

// Substituicoes traz só o jogo e a equipe de cada troca.
func (t *Temporada) Substituicoes() []Substituicao {
	return memo(t, "substituicoes", func() []Substituicao {
		v, _ := base.Ler[Substituicao](filepath.Join(t.pasta, "lances.parquet"))
		return slices.Clip(slices.DeleteFunc(v, func(x Substituicao) bool { return x.Tipo != "substitution" }))
	})
}

type Substituicao struct {
	Jogo string `parquet:"jogo,dict"`
	Time int64  `parquet:"time"`
	Tipo string `parquet:"tipo,dict"`
}

func (t *Temporada) Confrontos() []base.Confronto {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.conf == nil {
		t.conf, _ = base.Ler[base.Confronto](filepath.Join(t.pasta, "confrontos.parquet"))
	}
	return t.conf
}

// memo guarda poucos resultados caros por temporada.
func memo[T any](t *Temporada, chave string, f func() T) T {
	t.mu.Lock()
	if v, ok := t.cache[chave]; ok {
		t.mu.Unlock()
		return v.(T)
	}
	t.mu.Unlock()
	v := f()
	t.mu.Lock()
	defer t.mu.Unlock()
	if _, ok := t.cache[chave]; !ok {
		t.ordem = append(t.ordem, chave)
		if len(t.ordem) > 24 {
			delete(t.cache, t.ordem[0])
			t.ordem = t.ordem[1:]
		}
	}
	t.cache[chave] = v
	return v
}

// Acervo abre temporadas sob demanda e limita quantas ficam na memória.
type Acervo struct {
	Pasta   string
	Limite  int
	mu      sync.Mutex
	abertas map[int]*Temporada
	uso     []int
	carr    *Carreiras
	usado   time.Time // último pedido; zero depois de soltar a memória
}

func NovoAcervo(pasta string) *Acervo {
	return &Acervo{Pasta: pasta, Limite: 3, abertas: map[int]*Temporada{}}
}

func (a *Acervo) Instaladas() []int { return base.Instaladas(a.Pasta) }

func (a *Acervo) Abrir(ano int) (*Temporada, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.usado = time.Now()
	if t := a.abertas[ano]; t != nil {
		for i, u := range a.uso {
			if u == ano {
				a.uso = append(append(a.uso[:i:i], a.uso[i+1:]...), ano)
				break
			}
		}
		return t, nil
	}
	t, err := carregar(filepath.Join(a.Pasta, strconv.Itoa(ano)), ano)
	if err != nil {
		return nil, err
	}
	a.abertas[ano] = t
	a.uso = append(a.uso, ano)
	if len(a.uso) > a.Limite {
		delete(a.abertas, a.uso[0])
		a.uso = a.uso[1:]
	}
	return t, nil
}

// Esquecer descarta a temporada da memória depois de uma atualização.
func (a *Acervo) Esquecer(ano int) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.abertas, ano)
	for i, u := range a.uso {
		if u == ano {
			a.uso = append(a.uso[:i], a.uso[i+1:]...)
			break
		}
	}
	a.carr = nil
}
