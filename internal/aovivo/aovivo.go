// Package aovivo lê a NBA LiveData: placar do dia, box score e lances.
package aovivo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

const Raiz = "https://cdn.nba.com/static/json/liveData/"

type Cliente struct {
	Raiz    string
	HTTP    *http.Client
	Reserva string
	Liga    Ligacao // sem ela, a ESPN não é usada

	mu      sync.Mutex
	recusa  time.Time
	motivo  string
	eventos map[string]string
}

func Novo() *Cliente {
	return &Cliente{Raiz: Raiz, Reserva: Reserva, HTTP: &http.Client{Timeout: 20 * time.Second}}
}

func (c *Cliente) ler(ctx context.Context, fonte, url string, v any) error {
	var ult error
	for i := 0; i < 3; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(i*i) * time.Second):
			}
		}
		req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
		if err != nil {
			return err
		}
		req.Header.Set("Accept", "application/json")
		r, err := c.HTTP.Do(req)
		if err != nil {
			ult = fmt.Errorf("a %s não respondeu", fonte)
			continue
		}
		if r.StatusCode != 200 {
			r.Body.Close()
			ult = fmt.Errorf("a %s recusou a leitura (código %d)", fonte, r.StatusCode)
			if r.StatusCode == 403 || r.StatusCode == 404 {
				return ult
			}
			continue
		}
		err = json.NewDecoder(r.Body).Decode(v)
		r.Body.Close()
		if err == nil {
			return nil
		}
		ult = fmt.Errorf("resposta inválida da %s", fonte)
	}
	return ult
}

type lado struct {
	TeamID      int64  `json:"teamId"`
	TeamTricode string `json:"teamTricode"`
	Score       int    `json:"score"`
	Players     []struct {
		PersonID   int64  `json:"personId"`
		Name       string `json:"name"`
		Starter    string `json:"starter"`
		OnCourt    string `json:"oncourt"`
		Statistics struct {
			Minutes string  `json:"minutes"`
			Points  int     `json:"points"`
			Reb     int     `json:"reboundsTotal"`
			Ast     int     `json:"assists"`
			Stl     int     `json:"steals"`
			Blk     int     `json:"blocks"`
			Tov     int     `json:"turnovers"`
			FGM     int     `json:"fieldGoalsMade"`
			FGA     int     `json:"fieldGoalsAttempted"`
			FG3M    int     `json:"threePointersMade"`
			FG3A    int     `json:"threePointersAttempted"`
			FTM     int     `json:"freeThrowsMade"`
			FTA     int     `json:"freeThrowsAttempted"`
			PM      float64 `json:"plusMinusPoints"`
		} `json:"statistics"`
	} `json:"players"`
}

type JogoVivo struct {
	ID     string `json:"id"`
	Status int    `json:"status"` // 1 antes, 2 em andamento, 3 encerrado
	Texto  string `json:"texto"`
	Per    int    `json:"per"`
	Rel    int    `json:"rel"`
	Inicio string `json:"inicio"`
	Casa   int64  `json:"casa"`
	Fora   int64  `json:"fora"`
	SiglaC string `json:"siglaCasa"`
	SiglaF string `json:"siglaFora"`
	PC     int    `json:"pc"`
	PF     int    `json:"pf"`
	Evento string `json:"evento,omitempty"` // número do jogo na ESPN, para reabrir em outro dia
}

type Dia struct {
	Data  string     `json:"data"`
	Lido  string     `json:"lido"`
	Fonte string     `json:"fonte"`
	Aviso string     `json:"aviso,omitempty"` // por que a NBA não foi usada
	Jogos []JogoVivo `json:"jogos"`
}

func Relogio(s string) int {
	s = strings.TrimSuffix(strings.TrimPrefix(s, "PT"), "S")
	m, g, ok := strings.Cut(s, "M")
	if !ok {
		return 0
	}
	a, _ := strconv.Atoi(m)
	b, _ := strconv.ParseFloat(g, 64)
	return a*60 + int(b)
}

func (c *Cliente) placarNBA(ctx context.Context) (*Dia, error) {
	var x struct {
		Scoreboard struct {
			GameDate string `json:"gameDate"`
			Games    []struct {
				GameID         string `json:"gameId"`
				GameStatus     int    `json:"gameStatus"`
				GameStatusText string `json:"gameStatusText"`
				Period         int    `json:"period"`
				GameClock      string `json:"gameClock"`
				GameTimeUTC    string `json:"gameTimeUTC"`
				HomeTeam       lado   `json:"homeTeam"`
				AwayTeam       lado   `json:"awayTeam"`
			} `json:"games"`
		} `json:"scoreboard"`
	}
	if err := c.ler(ctx, FonteNBA, c.Raiz+"scoreboard/todaysScoreboard_00.json", &x); err != nil {
		return nil, err
	}
	if x.Scoreboard.GameDate == "" {
		return nil, fmt.Errorf("a NBA LiveData respondeu sem a data dos jogos")
	}
	d := &Dia{Data: x.Scoreboard.GameDate, Lido: time.Now().UTC().Format(time.RFC3339), Fonte: FonteNBA, Jogos: []JogoVivo{}}
	for _, g := range x.Scoreboard.Games {
		d.Jogos = append(d.Jogos, JogoVivo{g.GameID, g.GameStatus, strings.TrimSpace(g.GameStatusText), g.Period, Relogio(g.GameClock), g.GameTimeUTC,
			g.HomeTeam.TeamID, g.AwayTeam.TeamID, g.HomeTeam.TeamTricode, g.AwayTeam.TeamTricode, g.HomeTeam.Score, g.AwayTeam.Score, ""})
	}
	return d, nil
}

type LinhaBox struct {
	PID     int64   `json:"pid"`
	Nome    string  `json:"nome"`
	Time    int64   `json:"time"`
	Titular bool    `json:"titular"`
	Quadra  bool    `json:"quadra"`
	Seg     int     `json:"seg"`
	PTS     int     `json:"pts"`
	REB     int     `json:"reb"`
	AST     int     `json:"ast"`
	STL     int     `json:"stl"`
	BLK     int     `json:"blk"`
	TOV     int     `json:"tov"`
	FGM     int     `json:"fgm"`
	FGA     int     `json:"fga"`
	FG3M    int     `json:"fg3m"`
	FG3A    int     `json:"fg3a"`
	FTM     int     `json:"ftm"`
	FTA     int     `json:"fta"`
	PM      float64 `json:"pm"`
}

type LanceVivo struct {
	N    int    `json:"n"`
	Per  int    `json:"per"`
	Rel  int    `json:"rel"`
	Time int64  `json:"time"`
	Desc string `json:"desc"`
	PC   int    `json:"pc"`
	PF   int    `json:"pf"`
}

type Detalhe struct {
	JogoVivo
	Lido   string      `json:"lido"`
	Fonte  string      `json:"fonte"`
	Box    []LinhaBox  `json:"box"`
	Lances []LanceVivo `json:"lances"`
	Erro   string      `json:"erro"`
}

func (c *Cliente) jogoNBA(ctx context.Context, id string) (*Detalhe, error) {
	var x struct {
		Game struct {
			GameID         string `json:"gameId"`
			GameStatus     int    `json:"gameStatus"`
			GameStatusText string `json:"gameStatusText"`
			Period         int    `json:"period"`
			GameClock      string `json:"gameClock"`
			GameTimeUTC    string `json:"gameTimeUTC"`
			HomeTeam       lado   `json:"homeTeam"`
			AwayTeam       lado   `json:"awayTeam"`
		} `json:"game"`
	}
	if err := c.ler(ctx, FonteNBA, c.Raiz+"boxscore/boxscore_"+id+".json", &x); err != nil {
		return nil, err
	}
	g := x.Game
	d := &Detalhe{JogoVivo: JogoVivo{g.GameID, g.GameStatus, strings.TrimSpace(g.GameStatusText), g.Period, Relogio(g.GameClock), g.GameTimeUTC, g.HomeTeam.TeamID, g.AwayTeam.TeamID,
		g.HomeTeam.TeamTricode, g.AwayTeam.TeamTricode, g.HomeTeam.Score, g.AwayTeam.Score, ""}, Lido: time.Now().UTC().Format(time.RFC3339), Fonte: FonteNBA, Box: []LinhaBox{}, Lances: []LanceVivo{}}
	for _, l := range []lado{g.HomeTeam, g.AwayTeam} {
		for _, p := range l.Players {
			s := p.Statistics
			d.Box = append(d.Box, LinhaBox{p.PersonID, p.Name, l.TeamID, p.Starter == "1", p.OnCourt == "1", Relogio(s.Minutes), s.Points, s.Reb, s.Ast, s.Stl, s.Blk, s.Tov, s.FGM, s.FGA, s.FG3M, s.FG3A, s.FTM, s.FTA, s.PM})
		}
	}
	var y struct {
		Game struct {
			Actions []struct {
				ActionNumber int    `json:"actionNumber"`
				Clock        string `json:"clock"`
				Period       int    `json:"period"`
				TeamID       int64  `json:"teamId"`
				Description  string `json:"description"`
				ScoreHome    string `json:"scoreHome"`
				ScoreAway    string `json:"scoreAway"`
			} `json:"actions"`
		} `json:"game"`
	}
	if err := c.ler(ctx, FonteNBA, c.Raiz+"playbyplay/playbyplay_"+id+".json", &y); err != nil {
		d.Erro = "Lances indisponíveis: " + err.Error()
		return d, nil
	}
	for _, a := range y.Game.Actions {
		h, _ := strconv.Atoi(a.ScoreHome)
		w, _ := strconv.Atoi(a.ScoreAway)
		d.Lances = append(d.Lances, LanceVivo{a.ActionNumber, a.Period, Relogio(a.Clock), a.TeamID, a.Description, h, w})
	}
	return d, nil
}
