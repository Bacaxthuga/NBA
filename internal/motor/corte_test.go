package motor

import (
	"testing"

	"quadranba/internal/base"
)

// Com corte anterior ao jogo, nada entre o corte e o jogo pode mudar a previsão;
// e o resumo dos cartões tem de bater com a previsão completa.
func TestPrevisaoRespeitaCorte(t *testing.T) {
	a := acervo(t, 2025)
	s, _ := a.Abrir(2025)
	const corte, dia = "2026-01-05", "2026-01-10"
	var id string
	for i := range s.Jogos {
		if s.Jogos[i].Data == dia {
			id = s.Jogos[i].ID
			break
		}
	}
	p1, err := a.PreverCom(s, id, nil, corte)
	if err != nil {
		t.Fatal(err)
	}
	r := a.Chances(s, []*base.Jogo{s.JogoIdx[id]}, corte)[id]
	if r.Casa != p1.Chance || r.PtsCasa != p1.PtsCasa || r.PtsFora != p1.PtsFora {
		t.Errorf("cartão %v e previsão %v diferem", r, p1.Chance)
	}
	if p1.Boletim != "" || p1.Corte != "2026-01-06" {
		t.Errorf("boletim %q e corte %q usam dados posteriores", p1.Boletim, p1.Corte)
	}
	b := acervo(t)
	u, _ := b.Abrir(2025)
	for i := range u.Jogos {
		if u.Jogos[i].Data > corte && u.Jogos[i].Final {
			u.Jogos[i].PC, u.Jogos[i].PF = 200, 50
		}
	}
	for i := range u.Atu {
		if u.JogoIdx[u.Atu[i].Jogo].Data > corte {
			u.Atu[i].PTS, u.Atu[i].Seg = 99, 100
		}
	}
	p2, err := b.PreverCom(u, id, nil, corte)
	if err != nil {
		t.Fatal(err)
	}
	if p1.Chance != p2.Chance || p1.Casa[0].Media["pts"] != p2.Casa[0].Media["pts"] {
		t.Errorf("a previsão usou jogos depois do corte: %v e %v", p1.Chance, p2.Chance)
	}
	// Sem corte, a rota curta e a completa também coincidem.
	p3, _ := a.Prever(s, id, nil)
	if c := a.Chances(s, []*base.Jogo{s.JogoIdx[id]}, "")[id]; c.Casa != p3.Chance {
		t.Errorf("cartão %v e previsão %v diferem", c.Casa, p3.Chance)
	}
}
