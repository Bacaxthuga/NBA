package aovivo

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// Formato público da NBA LiveData com valores sintéticos.
const placar = `{"scoreboard":{"gameDate":"2099-01-01","games":[{"gameId":"0029900001","gameStatus":2,"gameStatusText":"Q5 2:00","period":5,"gameClock":"PT02M00.00S","gameTimeUTC":"2099-01-02T00:30:00Z","homeTeam":{"teamId":1,"teamTricode":"AAA","score":110},"awayTeam":{"teamId":2,"teamTricode":"BBB","score":108}}]}}`

func TestPlacar(t *testing.T) {
	cod := 200
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(cod)
		if strings.Contains(r.URL.Path, "scoreboard") {
			w.Write([]byte(placar))
		}
	}))
	defer s.Close()
	c := &Cliente{Raiz: s.URL + "/", HTTP: s.Client()}
	d, err := c.Placar(context.Background())
	if err != nil || len(d.Jogos) != 1 || d.Jogos[0].Per != 5 || d.Jogos[0].Rel != 120 || d.Jogos[0].PC != 110 {
		t.Fatalf("%+v %v", d, err)
	}
	cod = 403
	if _, err := c.Placar(context.Background()); err == nil || !strings.Contains(err.Error(), "403") {
		t.Errorf("erro sem motivo: %v", err)
	}
}

type ligaFalsa struct{}

func (ligaFalsa) Equipe(n string) (int64, string) {
	return map[string]int64{"Alfa": 1, "Beta": 2}[n], map[string]string{"Alfa": "AAA", "Beta": "BBB"}[n]
}
func (ligaFalsa) Partida(c, f int64, _ time.Time) string { return "0029900001" }
func (ligaFalsa) Atleta(t int64, n string) int64         { return map[string]int64{"Fulano": 77}[n] }

const comp = `{"id":"9","date":"2099-01-02T00:30Z","status":{"displayClock":"42.3","period":5,"type":{"state":"in","shortDetail":"42.3 - OT"}},"competitors":[{"homeAway":"home","score":"110","team":{"id":"5","displayName":"Alfa"}},{"homeAway":"away","score":"108","team":{"id":"6","displayName":"Beta"}}]}`

// Quando a NBA recusa, a ESPN assume, e a NBA não volta a ser consultada na mesma hora.
func TestReservaESPN(t *testing.T) {
	nba := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasPrefix(r.URL.Path, "/nba/"):
			nba++
			w.WriteHeader(403)
		case r.URL.Path == "/espn/scoreboard":
			w.Write([]byte(`{"day":{"date":"2099-01-01"},"events":[{"id":"9","competitions":[` + comp + `]}]}`))
		case r.URL.Path == "/espn/summary" && r.URL.Query().Get("event") == "9":
			w.Write([]byte(`{"header":{"competitions":[` + comp + `]},"boxscore":{"players":[{"team":{"id":"5"},"statistics":[{"keys":["minutes","points","fieldGoalsMade-fieldGoalsAttempted","plusMinus"],"athletes":[{"starter":true,"stats":["30","20","8-15","+4"],"athlete":{"displayName":"Fulano"}}]}]}]},"plays":[{"sequenceNumber":"3","text":"x","homeScore":2,"period":{"number":1},"clock":{"displayValue":"11:40"},"team":{"id":"5"}}]}`))
		default:
			w.WriteHeader(404)
		}
	}))
	defer s.Close()
	c := &Cliente{Raiz: s.URL + "/nba/", Reserva: s.URL + "/espn/", HTTP: s.Client(), Liga: ligaFalsa{}}
	for range 2 {
		d, err := c.Placar(context.Background())
		if err != nil || d.Fonte != FonteESPN || d.Jogos[0].ID != "0029900001" || d.Jogos[0].Rel != 42 || d.Jogos[0].PC != 110 || d.Jogos[0].Texto != "1ª prorrogação, 42.3" {
			t.Fatalf("%+v %v", d, err)
		}
	}
	if nba != 1 {
		t.Errorf("a NBA foi consultada %d vezes", nba)
	}
	j, err := c.Jogo(context.Background(), "0029900001")
	if err != nil || len(j.Box) != 1 || j.Box[0].PID != 77 || j.Box[0].FGA != 15 || j.Box[0].PM != 4 || j.Lances[0].Rel != 700 || j.Lances[0].Time != 1 {
		t.Fatalf("%+v %v", j, err)
	}
}

// O motivo da recusa acompanha o placar da ESPN enquanto ela durar.
func TestMotivoDaRecusa(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/nba/") {
			w.WriteHeader(403)
			return
		}
		w.Write([]byte(`{"day":{"date":"2099-01-01"},"events":[{"id":"9","competitions":[` + comp + `]}]}`))
	}))
	defer s.Close()
	c := &Cliente{Raiz: s.URL + "/nba/", Reserva: s.URL + "/espn/", HTTP: s.Client(), Liga: ligaFalsa{}}
	for range 2 {
		if d, err := c.Placar(context.Background()); err != nil || d.Aviso != "a NBA LiveData recusou a leitura (código 403)" {
			t.Fatalf("%+v %v", d, err)
		}
	}
	if m, h := c.Recusa(); m == "" || h.IsZero() {
		t.Error("recusa sem registro")
	}
}
