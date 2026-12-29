package motor

import (
	"math"
	"testing"
)

// Antes de sair o boletim do jogo, quem estava fora na véspera não pode aparecer
// com 100% de chance de jogar, e as chances previstas precisam bater com o que ocorreu.
func TestChanceDeJogarAntesDoBoletim(t *testing.T) {
	ac := acervo(t, 2025)
	s, err := ac.Abrir(2025)
	if err != nil {
		t.Fatal(err)
	}
	var n, brier float64
	faixa := [5][3]float64{}
	for i := 60; i < len(s.Jogos); i += 9 {
		j := &s.Jogos[i]
		if !j.Final {
			continue
		}
		p, err := ac.PreverCom(s, j.ID, nil, Somar(j.Data, -1))
		if err != nil {
			t.Fatal(err)
		}
		jogou := map[int64]bool{}
		for _, a := range s.AtuJogo[j.ID] {
			if a.Jogou() {
				jogou[a.PID] = true
			}
		}
		for _, l := range [][]ProjJogador{p.Casa, p.Fora} {
			minutos := 0.
			for _, x := range l {
				c, r := x.Chance.(float64)/100, 0.
				if jogou[x.PID] {
					r = 1
				}
				minutos += x.Min.(float64)
				n++
				brier += (c - r) * (c - r)
				q := &faixa[min(4, int(c*5))]
				q[0]++
				q[1] += c
				q[2] += r
			}
			if math.Abs(minutos-240) > 1.5 {
				t.Fatalf("%s: %.1f minutos", j.ID, minutos)
			}
		}
	}
	if brier/n > .16 { // tratar todos como disponíveis dava 0,30
		t.Fatalf("Brier %.3f", brier/n)
	}
	for _, q := range faixa {
		if q[0] < 100 || math.Abs(q[1]-q[2])/q[0] > .12 {
			t.Fatalf("previsto %.2f, real %.2f em %.0f casos", q[1]/q[0], q[2]/q[0], q[0])
		}
	}
}

// Jogo encerrado com boletim publicado não passa pela suposição.
func TestPresumirSoSemBoletim(t *testing.T) {
	ac := acervo(t, 2025)
	s, _ := ac.Abrir(2025)
	j := &s.Jogos[600]
	if r := s.presumir(j.Casa, j, j.Data, s.boletimPara(j, "")); r != nil {
		t.Fatal("jogo com boletim", j.ID)
	}
	perto := s.presumir(j.Casa, j, j.Data, nil)
	if len(perto) < 8 {
		t.Fatal("véspera sem suposição", len(perto))
	}
	// Quem está fora tem mais chance de voltar em um jogo mais distante.
	longe, n := s.presumir(j.Casa, j, Somar(j.Data, -7), nil), 0
	for pid, p := range longe {
		if q, ok := perto[pid]; ok && p.chance != seguir && q.chance != seguir && p.chance > q.chance {
			n++
		}
	}
	if n == 0 {
		t.Fatal("a distância até o jogo não mudou nenhuma chance")
	}
}

func TestChanceProximo(t *testing.T) {
	s, _ := acervo(t, 2025).Abrir(2025)
	const dia = "2026-01-15"
	c, n := s.ChanceProximo(Somar(dia, 1), dia), 0
	for _, l := range s.Situacoes(dia) {
		v, ok := c[l.PID]
		if !ok || l.Voltou != "" {
			continue
		}
		n++
		if v < 0 || v > 100 || grauLesao(l.Motivo) == 2 && l.Dias > 20 && v > 15 {
			t.Errorf("%s: %.0f%% (%s, fora há %d dias)", l.Nome, v, l.Motivo, l.Dias)
		}
	}
	if n < 40 {
		t.Fatal("poucos atletas", n)
	}
}
