package motor

import (
	"math"
	"testing"

	"quadranba/internal/base"
)

func perto(t *testing.T, nome string, v any, e, tol float64) {
	t.Helper()
	f, ok := v.(float64)
	if !ok || math.Abs(f-e) > tol {
		t.Errorf("%s = %v, esperado %v", nome, v, e)
	}
}

// Dez tentativas, seis acertos e soma de probabilidades 5,2: real 60%, esperado 52%, +8 p.p.
func TestShotMakingControlado(t *testing.T) {
	soma := 0.
	for _, p := range []float64{.7, .65, .6, .55, .5, .5, .45, .45, .4, .4} {
		soma += p
	}
	perto(t, "soma", soma, 5.2, 1e-9)
	perto(t, "real", 100*Taxa{6, 10}.P(), 60, 1e-9)
	perto(t, "esperado", 100*Div(soma, 10), 52, 1e-9)
	perto(t, "diferença", ShotMaking(6, 10, soma, 10), 8, 1e-9)
}

func sintetica(meus, pares int, acertoMeu, acertoPar func(int) bool) *Temporada {
	j := base.Jogo{ID: "0029900001", Fase: "RS", Data: "2099-11-01", Casa: 1, Fora: 2, PC: 100, PF: 90, Final: true}
	t := &Temporada{Ano: 2099, Jogos: []base.Jogo{j}, JogoIdx: map[string]*base.Jogo{}, AtuJogo: map[string][]*base.Atuacao{}, AtuPID: map[int64][]*base.Atuacao{},
		Cad: map[int64]*base.Jogador{}, Eq: map[int64]*base.Equipe{}, cache: map[string]any{}, arr: []base.Arremesso{}}
	t.JogoIdx[j.ID] = &t.Jogos[0]
	for _, p := range []int64{10, 11, 12} {
		t.Cad[p] = &base.Jogador{PID: p, Nome: "Sintético", Pos: "C", Time: 1}
		a := &base.Atuacao{Jogo: j.ID, PID: p, Time: 1, Pos: "C", Seg: 1200}
		t.AtuPID[p] = append(t.AtuPID[p], a)
		t.AtuJogo[j.ID] = append(t.AtuJogo[j.ID], a)
	}
	add := func(p int64, i int, ok bool) {
		t.arr = append(t.arr, base.Arremesso{Jogo: j.ID, PID: p, Time: 1, Per: 1, Rel: 400, Zona: "Garrafão", Dist: 6, Val: 2, Tipo: "Hook Shot", Made: ok, Loc: true, X: 10, Y: 50})
	}
	for i := range meus {
		add(10, i, acertoMeu(i))
	}
	for i := range pares {
		add(11+int64(i%2), i, acertoPar(i))
	}
	return t
}

func TestProprioAtletaForaDaReferencia(t *testing.T) {
	par := func(i int) bool { return i%2 == 0 }
	var antes any
	for k, meu := range []func(int) bool{func(int) bool { return true }, func(int) bool { return false }} {
		r, err := sintetica(500, 400, meu, par).MapaJogador(10, Recorte{Fase: "RS"}, FiltroArr{})
		if err != nil {
			t.Fatal(err)
		}
		if r.NPares != 2 {
			t.Fatalf("pares = %d, esperado 2", r.NPares)
		}
		x := r.Zonas[0].XFG
		perto(t, "esperado", x, 50, .5)
		if k == 1 && x != antes {
			t.Errorf("a referência mudou com os arremessos do próprio atleta: %v e %v", antes, x)
		}
		antes = x
	}
}

func TestFormulas(t *testing.T) {
	perto(t, "TS%", TS(30, 20, 10), 100*30/(2*24.4), 1e-9)
	perto(t, "relógio no fim do 4º", float64(Decorrido(4, 0)), 2880, 0)
	perto(t, "relógio na prorrogação", float64(Decorrido(5, 300)), 2880, 0)
	perto(t, "relógio na 2ª prorrogação", float64(Decorrido(6, 0)), 3480, 0)
	if Num(math.NaN()) != nil || Num(math.Inf(1)) != nil {
		t.Error("valor indefinido deveria ficar vazio")
	}
	if Idade("1984-12-30", "2009-12-29") != 24 || Idade("1984-12-30", "2009-12-30") != 25 {
		t.Error("idade errada no aniversário")
	}
}

func TestChanceMandante(t *testing.T) {
	a, b := ChanceMandante(10, 60, .5), ChanceMandante(-10, 60, .5)
	if a < .9 || b > .1 || ChanceMandante(3, 0, .5) < .99 {
		t.Errorf("chances incoerentes: %v %v", a, b)
	}
	// 22 pontos no meio do 2º quarto não decidem um jogo; 5 no último minuto quase.
	if c := ChanceMandante(-22, 1800, 0); c < .04 || c > .2 {
		t.Errorf("22 atrás a 30 minutos do fim: %v", c)
	}
	if c := ChanceMandante(5, 30, 0); c < .95 {
		t.Errorf("5 à frente a 30 segundos do fim: %v", c)
	}
	if c := ChanceMandante(0, 2880, 6); c < .6 || c > .75 {
		t.Errorf("favorito por 6 antes do jogo: %v", c)
	}
}
