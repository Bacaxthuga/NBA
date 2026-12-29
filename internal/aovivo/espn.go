package aovivo

import (
	"context"
	"fmt"
	"maps"
	"strconv"
	"strings"
	"time"
)

// Reserva é o placar público da ESPN, usado quando a NBA recusa a leitura.
const Reserva = "https://site.api.espn.com/apis/site/v2/sports/basketball/nba/"

const (
	FonteNBA  = "NBA LiveData"
	FonteESPN = "ESPN"
)

// Ligacao traduz nomes da ESPN para os identificadores da base local.
type Ligacao interface {
	Equipe(nome string) (id int64, sigla string)
	Partida(casa, fora int64, inicio time.Time) string // "" quando o calendário não tem o jogo
	Atleta(time int64, nome string) int64              // 0 quando não reconhecido
}

type statusESPN struct {
	Clock        float64 `json:"clock"`
	DisplayClock string  `json:"displayClock"`
	Period       int     `json:"period"`
	Type         struct {
		State       string `json:"state"`
		ShortDetail string `json:"shortDetail"`
	} `json:"type"`
}

type compESPN struct {
	ID          string     `json:"id"`
	Date        string     `json:"date"`
	Status      statusESPN `json:"status"`
	Competitors []struct {
		HomeAway string `json:"homeAway"`
		Score    string `json:"score"`
		Team     struct {
			ID           string `json:"id"`
			DisplayName  string `json:"displayName"`
			Abbreviation string `json:"abbreviation"`
		} `json:"team"`
	} `json:"competitors"`
}

func relogioESPN(s string) int {
	m, g, ok := strings.Cut(s, ":")
	if !ok { // último minuto: "42.3"
		f, _ := strconv.ParseFloat(s, 64)
		return int(f)
	}
	a, _ := strconv.Atoi(m)
	b, _ := strconv.Atoi(g)
	return a*60 + b
}

func (c *Cliente) partida(x compESPN, evento string) (JogoVivo, map[string]int64) {
	j := JogoVivo{Status: map[string]int{"pre": 1, "in": 2, "post": 3}[x.Status.Type.State], Per: x.Status.Period, Rel: relogioESPN(x.Status.DisplayClock), Inicio: x.Date}
	ini, _ := time.Parse("2006-01-02T15:04Z07:00", x.Date)
	if !ini.IsZero() {
		j.Inicio = ini.UTC().Format(time.RFC3339)
	}
	ids := map[string]int64{}
	for _, t := range x.Competitors {
		id, sg := c.Liga.Equipe(t.Team.DisplayName)
		if sg == "" {
			sg = t.Team.Abbreviation
		}
		ids[t.Team.ID] = id
		p, _ := strconv.Atoi(t.Score)
		if t.HomeAway == "home" {
			j.Casa, j.SiglaC, j.PC = id, sg, p
		} else {
			j.Fora, j.SiglaF, j.PF = id, sg, p
		}
	}
	switch {
	case j.Status == 3 && j.Per > 4:
		j.Texto = "Encerrado após prorrogação"
	case j.Status == 3:
		j.Texto = "Encerrado"
	case j.Status == 2 && j.Per > 4:
		j.Texto = fmt.Sprintf("%dª prorrogação, %s", j.Per-4, x.Status.DisplayClock)
	case j.Status == 2 && strings.EqualFold(x.Status.Type.ShortDetail, "Halftime"):
		j.Texto = "Intervalo"
	case j.Status == 2:
		j.Texto = fmt.Sprintf("%dº período, %s", j.Per, x.Status.DisplayClock)
	default:
		j.Texto = "Antes do jogo"
	}
	if j.ID = c.Liga.Partida(j.Casa, j.Fora, ini); j.ID == "" {
		j.ID = "espn-" + evento
	}
	return j, ids
}

func (c *Cliente) placarESPN(ctx context.Context) (*Dia, error) {
	var x struct {
		Day struct {
			Date string `json:"date"`
		} `json:"day"`
		Events []struct {
			ID           string     `json:"id"`
			Competitions []compESPN `json:"competitions"`
		} `json:"events"`
	}
	if err := c.ler(ctx, FonteESPN, c.Reserva+"scoreboard", &x); err != nil {
		return nil, err
	}
	if x.Day.Date == "" {
		return nil, fmt.Errorf("a ESPN respondeu sem a data dos jogos")
	}
	d := &Dia{Data: x.Day.Date, Lido: time.Now().UTC().Format(time.RFC3339), Fonte: FonteESPN, Jogos: []JogoVivo{}}
	ev := map[string]string{}
	for _, e := range x.Events {
		if len(e.Competitions) == 0 {
			continue
		}
		j, _ := c.partida(e.Competitions[0], e.ID)
		j.Evento = e.ID
		ev[j.ID] = e.ID
		d.Jogos = append(d.Jogos, j)
	}
	c.Lembrar(ev)
	return d, nil
}

// Lembrar guarda o número na ESPN de jogos já lidos, inclusive de outros dias.
func (c *Cliente) Lembrar(ev map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.eventos == nil {
		c.eventos = map[string]string{}
	}
	maps.Copy(c.eventos, ev)
}

func (c *Cliente) eventoDe(ctx context.Context, id string) (string, error) {
	if e, ok := strings.CutPrefix(id, "espn-"); ok {
		return e, nil
	}
	c.mu.Lock()
	e := c.eventos[id]
	c.mu.Unlock()
	if e != "" {
		return e, nil
	}
	if _, err := c.placarESPN(ctx); err != nil {
		return "", err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if e = c.eventos[id]; e == "" {
		return "", fmt.Errorf("este jogo não está entre os últimos placares lidos da ESPN")
	}
	return e, nil
}

func par(s string) (int, int) {
	a, b, _ := strings.Cut(s, "-")
	x, _ := strconv.Atoi(a)
	y, _ := strconv.Atoi(b)
	return x, y
}

func (c *Cliente) jogoESPN(ctx context.Context, id string) (*Detalhe, error) {
	ev, err := c.eventoDe(ctx, id)
	if err != nil {
		return nil, err
	}
	if _, err := strconv.ParseUint(ev, 10, 64); err != nil {
		return nil, fmt.Errorf("jogo desconhecido")
	}
	var x struct {
		Header struct {
			Competitions []compESPN `json:"competitions"`
		} `json:"header"`
		Boxscore struct {
			Players []struct {
				Team struct {
					ID string `json:"id"`
				} `json:"team"`
				Statistics []struct {
					Keys     []string `json:"keys"`
					Athletes []struct {
						Active  bool     `json:"active"`
						Starter bool     `json:"starter"`
						Stats   []string `json:"stats"`
						Athlete struct {
							DisplayName string `json:"displayName"`
						} `json:"athlete"`
					} `json:"athletes"`
				} `json:"statistics"`
			} `json:"players"`
		} `json:"boxscore"`
		Plays []struct {
			Seq    string `json:"sequenceNumber"`
			Text   string `json:"text"`
			Away   int    `json:"awayScore"`
			Home   int    `json:"homeScore"`
			Period struct {
				Number int `json:"number"`
			} `json:"period"`
			Clock struct {
				DisplayValue string `json:"displayValue"`
			} `json:"clock"`
			Team struct {
				ID string `json:"id"`
			} `json:"team"`
		} `json:"plays"`
	}
	if err := c.ler(ctx, FonteESPN, c.Reserva+"summary?event="+ev, &x); err != nil {
		return nil, err
	}
	if len(x.Header.Competitions) == 0 {
		return nil, fmt.Errorf("resposta inválida da ESPN")
	}
	j, ids := c.partida(x.Header.Competitions[0], ev)
	d := &Detalhe{JogoVivo: j, Lido: time.Now().UTC().Format(time.RFC3339), Fonte: FonteESPN, Box: []LinhaBox{}, Lances: []LanceVivo{}}
	for _, t := range x.Boxscore.Players {
		tm := ids[t.Team.ID]
		if len(t.Statistics) == 0 {
			continue
		}
		s := t.Statistics[0]
		n := 0
		for _, a := range s.Athletes {
			if a.Active {
				n++
			}
		}
		for _, a := range s.Athletes {
			v := map[string]string{}
			for i, k := range s.Keys {
				if i < len(a.Stats) {
					v[k] = a.Stats[i]
				}
			}
			num := func(k string) int { z, _ := strconv.Atoi(strings.TrimPrefix(v[k], "+")); return z }
			b := LinhaBox{PID: c.Liga.Atleta(tm, a.Athlete.DisplayName), Nome: a.Athlete.DisplayName, Time: tm, Titular: a.Starter, Quadra: a.Active && n == 5, Seg: num("minutes") * 60,
				PTS: num("points"), REB: num("rebounds"), AST: num("assists"), STL: num("steals"), BLK: num("blocks"), TOV: num("turnovers"), PM: float64(num("plusMinus"))}
			b.FGM, b.FGA = par(v["fieldGoalsMade-fieldGoalsAttempted"])
			b.FG3M, b.FG3A = par(v["threePointFieldGoalsMade-threePointFieldGoalsAttempted"])
			b.FTM, b.FTA = par(v["freeThrowsMade-freeThrowsAttempted"])
			d.Box = append(d.Box, b)
		}
	}
	for _, p := range x.Plays {
		n, _ := strconv.Atoi(p.Seq)
		d.Lances = append(d.Lances, LanceVivo{n, p.Period.Number, relogioESPN(p.Clock.DisplayValue), ids[p.Team.ID], p.Text, p.Home, p.Away})
	}
	return d, nil
}

// reserva informa se a NBA recusou a leitura há pouco; evita insistir a cada 20 s.
func (c *Cliente) usarReserva() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Liga != nil && time.Since(c.recusa) < time.Hour
}

func (c *Cliente) recusou(err error) {
	c.mu.Lock()
	c.recusa, c.motivo = time.Now(), err.Error()
	c.mu.Unlock()
}

// Recusa devolve o motivo e a hora da última falha da NBA nesta sessão.
func (c *Cliente) Recusa() (string, time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.motivo, c.recusa
}

// Placar lê a NBA e, se ela falhar, a ESPN. O erro final cita as duas.
func (c *Cliente) Placar(ctx context.Context) (*Dia, error) {
	var err error
	if !c.usarReserva() {
		d, e := c.placarNBA(ctx)
		if e == nil || c.Liga == nil || ctx.Err() != nil {
			return d, e
		}
		err = e
		c.recusou(e)
	}
	d, e := c.placarESPN(ctx)
	if e != nil && err != nil {
		return nil, fmt.Errorf("%w; %w", err, e)
	}
	if d != nil {
		d.Aviso, _ = c.Recusa()
	}
	return d, e
}

func (c *Cliente) Jogo(ctx context.Context, id string) (*Detalhe, error) {
	if !c.usarReserva() && !strings.HasPrefix(id, "espn-") {
		d, e := c.jogoNBA(ctx, id)
		if e == nil || c.Liga == nil || ctx.Err() != nil {
			return d, e
		}
		c.recusou(e)
	}
	return c.jogoESPN(ctx, id)
}
