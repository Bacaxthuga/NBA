package franquia

import (
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
)

func universo(t *testing.T, n int) *Universo {
	var ts []*Time
	var as []*Atleta
	for i := 1; i <= n; i++ {
		ts = append(ts, &Time{ID: int64(i), Sigla: fmt.Sprintf("T%02d", i), Nome: fmt.Sprintf("Equipe sintética %d", i)})
		for k := range 14 {
			as = append(as, &Atleta{ID: int64(i*100 + k), Nome: fmt.Sprintf("Atleta %d-%d", i, k), Pos: []string{"G", "F", "C"}[k%3], Idade: 20 + k, OVR: 60 + float64((i*7+k*5)%30), Pot: 90, Time: int64(i)})
		}
	}
	u, err := Novo("teste", "Teste", 2026, 1, ts, as, 42)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestCalendario82(t *testing.T) {
	u := universo(t, 30)
	n, tot := map[int64]int{}, 0
	for _, rod := range u.Jogos {
		vis := map[int64]bool{}
		for _, j := range rod {
			if vis[j.Casa] || vis[j.Fora] || j.Casa == j.Fora {
				t.Fatal("equipe com dois jogos na mesma rodada")
			}
			vis[j.Casa], vis[j.Fora] = true, true
			n[j.Casa]++
			n[j.Fora]++
			tot++
		}
	}
	if tot != 1230 {
		t.Fatalf("%d jogos", tot)
	}
	for id, x := range n {
		if x != 82 {
			t.Errorf("equipe %d com %d jogos", id, x)
		}
	}
}

func TestTemporadasCompletas(t *testing.T) {
	u := universo(t, 30)
	for ano := range 4 {
		if err := u.Avancar(200); err != nil {
			t.Fatal(err)
		}
		v, d := 0, 0
		for _, x := range u.Times {
			v, d = v+x.V, d+x.D
		}
		if v != 1230 || d != 1230 || u.Fase != "playoffs" || len(u.Series) != 8 {
			t.Fatalf("ano %d: %d V, %d D, fase %s, %d séries", ano, v, d, u.Fase, len(u.Series))
		}
		cl := map[int64]bool{}
		for _, x := range u.Class()[:16] {
			cl[x.ID] = true
		}
		for _, s := range u.Series {
			if !cl[s.A] || !cl[s.B] {
				t.Fatal("classificado fora dos 16 melhores")
			}
		}
		for u.Fase == "playoffs" {
			if err := u.Avancar(1); err != nil {
				t.Fatal(err)
			}
		}
		if u.Fase != "draft" || len(u.Historico) != ano+1 {
			t.Fatalf("fase %s, %d campeões", u.Fase, len(u.Historico))
		}
		if err := u.Draftar(u.Classe[0].ID); err != nil {
			t.Fatal(err)
		}
		if u.Ano != 2027+ano || u.Fase != "regular" {
			t.Fatalf("ano %d fase %s", u.Ano, u.Fase)
		}
		for _, x := range u.Times {
			if n := len(u.Elenco(x.ID)); n > 15 || n < 10 || (x.ID != u.Meu && n < 13) { // a equipe da pessoa só é completada até dez
				t.Errorf("elenco de %s com %d", x.Nome, n)
			}
		}
	}
}

func TestReabrirConservaEstado(t *testing.T) {
	a := universo(t, 30)
	a.Avancar(20)
	b, _ := json.Marshal(a)
	var c Universo
	if err := json.Unmarshal(b, &c); err != nil {
		t.Fatal(err)
	}
	a.Avancar(30)
	c.Avancar(30)
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(&c)
	if !reflect.DeepEqual(x, y) {
		t.Error("a simulação continua diferente depois de reabrir")
	}
}
