package base

import (
	"path/filepath"
	"sort"
	"strings"
)

// Jogada é um tipo de jogada (classificação Synergy publicada pela NBA) somado
// na fase inteira. Lado "A" é o ataque do atleta, "D" a defesa dele.
type Jogada struct {
	PID   int64   `parquet:"pid" json:"pid"`
	Time  int64   `parquet:"time" json:"time"`
	Nome  string  `parquet:"nome,dict" json:"nome"`
	Fase  string  `parquet:"fase,dict" json:"fase"`
	Lado  string  `parquet:"lado,dict" json:"lado"`
	Tipo  string  `parquet:"tipo,dict" json:"tipo"`
	Jogos int32   `parquet:"jogos" json:"jogos"`
	Pos   float64 `parquet:"posses" json:"posses"`
	Pts   float64 `parquet:"pts" json:"pts"`
	FGM   float64 `parquet:"fgm" json:"fgm"`
	FGA   float64 `parquet:"fga" json:"fga"`
	Freq  float64 `parquet:"freq" json:"freq"`     // % das posses do atleta
	EFG   float64 `parquet:"efg" json:"efg"`       // %
	Erro  float64 `parquet:"erro" json:"erro"`     // % das posses que viram erro
	Pct   float64 `parquet:"pct" json:"percentil"` // percentil publicado pela fonte
}

// Rastreio reúne os totais do rastreamento óptico na fase inteira.
type Rastreio struct {
	PID     int64   `parquet:"pid" json:"pid"`
	Time    int64   `parquet:"time" json:"time"`
	Nome    string  `parquet:"nome,dict" json:"nome"`
	Fase    string  `parquet:"fase,dict" json:"fase"`
	Jogos   int32   `parquet:"jogos" json:"jogos"`
	Min     float64 `parquet:"min" json:"min"`
	Inf     float64 `parquet:"inf" json:"inf"`
	InfFGM  float64 `parquet:"inffgm" json:"inffgm"`
	InfFGA  float64 `parquet:"inffga" json:"inffga"`
	InfPts  float64 `parquet:"infpts" json:"infpts"`
	InfAst  float64 `parquet:"infast" json:"infast"`
	InfTov  float64 `parquet:"inftov" json:"inftov"`
	RecFGM  float64 `parquet:"recfgm" json:"recfgm"` // recebe e arremessa
	RecFGA  float64 `parquet:"recfga" json:"recfga"`
	Rec3M   float64 `parquet:"rec3m" json:"rec3m"`
	Rec3A   float64 `parquet:"rec3a" json:"rec3a"`
	RecPts  float64 `parquet:"recpts" json:"recpts"`
	DriFGM  float64 `parquet:"drifgm" json:"drifgm"` // após drible
	DriFGA  float64 `parquet:"drifga" json:"drifga"`
	Dri3M   float64 `parquet:"dri3m" json:"dri3m"`
	Dri3A   float64 `parquet:"dri3a" json:"dri3a"`
	DriPts  float64 `parquet:"dripts" json:"dripts"`
	Passes  float64 `parquet:"passes" json:"passes"`
	Receb   float64 `parquet:"receb" json:"receb"`
	AstPot  float64 `parquet:"astpot" json:"astpot"`
	Ast2    float64 `parquet:"ast2" json:"ast2"`
	AstPts  float64 `parquet:"astpts" json:"astpts"`
	Toques  float64 `parquet:"toques" json:"toques"`
	Bola    float64 `parquet:"bola" json:"bola"` // minutos com a bola
	SegTq   float64 `parquet:"segtq" json:"segtq"`
	DribTq  float64 `parquet:"dribtq" json:"dribtq"`
	Poste   float64 `parquet:"poste" json:"poste"`
	PostePt float64 `parquet:"postept" json:"postept"`
	Garraf  float64 `parquet:"garraf" json:"garraf"`
	AroFGM  float64 `parquet:"arofgm" json:"arofgm"` // sofridos no aro como defensor
	AroFGA  float64 `parquet:"arofga" json:"arofga"`
	Reb     float64 `parquet:"reb" json:"reb"`
	RebDisp float64 `parquet:"rebdisp" json:"rebdisp"`
	RebCh   float64 `parquet:"rebch" json:"rebch"`
	Km      float64 `parquet:"km" json:"km"`
	Vel     float64 `parquet:"vel" json:"vel"` // km/h
}

// Esforco vem por jogo e por isso respeita período e data de corte.
type Esforco struct {
	Jogo   string  `parquet:"jogo,dict" json:"jogo"`
	PID    int64   `parquet:"pid" json:"pid"`
	Time   int64   `parquet:"time" json:"time"`
	Min    float64 `parquet:"min" json:"min"`
	Cont2  int32   `parquet:"cont2" json:"cont2"`
	Cont3  int32   `parquet:"cont3" json:"cont3"`
	Desvio int32   `parquet:"desvio" json:"desvio"`
	Carga  int32   `parquet:"carga" json:"carga"`
	Tela   int32   `parquet:"tela" json:"tela"`
	TelaPt int32   `parquet:"telapt" json:"telapt"`
	Soltas int32   `parquet:"soltas" json:"soltas"`
	Bloq   int32   `parquet:"bloq" json:"bloq"`
}

// Transacao é uma nota de movimentação publicada pela ESPN, no texto original.
type Transacao struct {
	Data  string `parquet:"data,dict" json:"data"`
	Time  int64  `parquet:"time" json:"time"`
	Tipo  string `parquet:"tipo,dict" json:"tipo"`
	Texto string `parquet:"texto" json:"texto"`
	PIDs  string `parquet:"pids" json:"pids"`      // atletas reconhecidos, separados por vírgula
	PT    string `parquet:"-" json:"pt,omitempty"` // tradução por regras; vazia quando não há segurança
}

// TiposJogada liga o nome do arquivo ao nome exibido.
var TiposJogada = []struct {
	Arq, Nome string
	Def       bool
}{{"isolation", "Isolamento", true}, {"prballhandler", "Pick and roll, condutor", true}, {"prrollman", "Pick and roll, bloqueador", true}, {"postup", "Poste baixo", true},
	{"spotup", "Parado para o arremesso", true}, {"handoff", "Mão a mão", true}, {"offscreen", "Saída de bloqueio", true}, {"cut", "Corte", false},
	{"offrebound", "Sobra de rebote", false}, {"transition", "Transição", false}, {"misc", "Outras", false}}

var familias = []string{"drives", "catchshoot", "pullupshot", "passing", "possessions", "defense", "rebounding", "speeddistance"}

func init() {
	for _, f := range []string{"regular-season", "playoffs"} {
		for _, t := range TiposJogada {
			for _, l := range []string{"offensive", "defensive"} {
				if l == "offensive" || t.Def {
					Tabelas = append(Tabelas, TabelaFonte{"jogadas/" + f + "_" + t.Arq + "_" + l, "nba_stats_synergy/" + f + "_" + t.Arq + "_" + l + "_totals", 2015, false})
				}
			}
		}
	}
	for _, f := range familias {
		Tabelas = append(Tabelas, TabelaFonte{"rastreio/" + f, "nba_stats_leaguedash/player_tracking_" + f, 2013, false})
	}
	Tabelas = append(Tabelas, TabelaFonte{"esforco", "nba_stats_game_hustle/game_hustle", 2015, false}, TabelaFonte{"transacoes", "espn_nba_transactions/transactions", 2026, false})
}

type opcionalFn func(chave string, cols []string, f func(Linha))

func faseTexto(s string) string {
	s = strings.ToLower(s)
	switch {
	case strings.HasPrefix(s, "regular"):
		return Regular
	case strings.HasPrefix(s, "playoff"):
		return Playoff
	}
	return ""
}

func lerJogadas(op opcionalFn) []Jogada {
	var v []Jogada
	for _, f := range []string{"regular-season", "playoffs"} {
		for _, t := range TiposJogada {
			for _, l := range []string{"offensive", "defensive"} {
				if l == "defensive" && !t.Def {
					continue
				}
				op("jogadas/"+f+"_"+t.Arq+"_"+l, []string{"player_id", "team_id", "poss", "pts"}, func(x Linha) {
					v = append(v, Jogada{x.I("player_id"), x.I("team_id"), x.S("player_name"), faseTexto(f), map[string]string{"offensive": "A", "defensive": "D"}[l], t.Nome, x.I32("gp"),
						x.F("poss"), x.F("pts"), x.F("fgm"), x.F("fga"), 100 * x.F("poss_pct"), 100 * x.F("efg_pct"), 100 * x.F("tov_poss_pct"), 100 * x.F("percentile")})
				})
			}
		}
	}
	return v
}

func lerRastreio(op opcionalFn) []Rastreio {
	type k struct {
		p, t int64
		f    string
	}
	m := map[k]*Rastreio{}
	para := map[string]func(*Rastreio, Linha){
		"drives": func(r *Rastreio, x Linha) {
			r.Inf, r.InfFGM, r.InfFGA, r.InfPts, r.InfAst, r.InfTov = x.F("drives"), x.F("drive_fgm"), x.F("drive_fga"), x.F("drive_pts"), x.F("drive_ast"), x.F("drive_tov")
		},
		"catchshoot": func(r *Rastreio, x Linha) {
			r.RecFGM, r.RecFGA, r.Rec3M, r.Rec3A, r.RecPts = x.F("catch_shoot_fgm"), x.F("catch_shoot_fga"), x.F("catch_shoot_fg3_m"), x.F("catch_shoot_fg3_a"), x.F("catch_shoot_pts")
		},
		"pullupshot": func(r *Rastreio, x Linha) {
			r.DriFGM, r.DriFGA, r.Dri3M, r.Dri3A, r.DriPts = x.F("pull_up_fgm"), x.F("pull_up_fga"), x.F("pull_up_fg3_m"), x.F("pull_up_fg3_a"), x.F("pull_up_pts")
		},
		"passing": func(r *Rastreio, x Linha) {
			r.Passes, r.Receb, r.AstPot, r.Ast2, r.AstPts = x.F("passes_made"), x.F("passes_received"), x.F("potential_ast"), x.F("secondary_ast"), x.F("ast_pts_created")
		},
		"possessions": func(r *Rastreio, x Linha) {
			r.Toques, r.Bola, r.SegTq, r.DribTq = x.F("touches"), x.F("time_of_poss"), x.F("avg_sec_per_touch"), x.F("avg_drib_per_touch")
			r.Poste, r.PostePt, r.Garraf = x.F("post_touches"), x.F("pts_per_post_touch"), x.F("paint_touches")
		},
		"defense": func(r *Rastreio, x Linha) { r.AroFGM, r.AroFGA = x.F("def_rim_fgm"), x.F("def_rim_fga") },
		"rebounding": func(r *Rastreio, x Linha) {
			r.Reb, r.RebDisp, r.RebCh = x.F("reb"), x.F("reb_contest"), x.F("reb_chances")
		},
		"speeddistance": func(r *Rastreio, x Linha) {
			r.Km, r.Vel = x.F("dist_miles")*1.609344, x.F("avg_speed")*1.609344
		},
	}
	for _, f := range familias {
		op("rastreio/"+f, []string{"player_id", "team_id", "season_type", "per_mode"}, func(x Linha) {
			fs := faseTexto(x.S("season_type"))
			if fs == "" || x.S("per_mode") != "Totals" {
				return
			}
			c := k{x.I("player_id"), x.I("team_id"), fs}
			r := m[c]
			if r == nil {
				r = &Rastreio{PID: c.p, Time: c.t, Nome: x.S("player_name"), Fase: fs, Jogos: x.I32("gp"), Min: x.F("min")}
				m[c] = r
			}
			para[f](r, x)
		})
	}
	v := make([]Rastreio, 0, len(m))
	for _, r := range m {
		v = append(v, *r)
	}
	sort.Slice(v, func(a, b int) bool {
		if v[a].PID != v[b].PID {
			return v[a].PID < v[b].PID
		}
		return v[a].Fase < v[b].Fase
	})
	return v
}

func lerEsforco(op opcionalFn, jogos map[string]*Jogo) []Esforco {
	var v []Esforco
	op("esforco", []string{"game_id", "player_id", "team_id", "deflections"}, func(x Linha) {
		if jogos[x.S("game_id")] == nil || segundos(x.S("minutes")) == 0 {
			return
		}
		v = append(v, Esforco{x.S("game_id"), x.I("player_id"), x.I("team_id"), float64(segundos(x.S("minutes"))) / 60, x.I32("contested_shots_2_pt"), x.I32("contested_shots_3_pt"),
			x.I32("deflections"), x.I32("charges_drawn"), x.I32("screen_assists"), x.I32("screen_ast_pts"), x.I32("loose_balls_recovered"), x.I32("box_outs")})
	})
	return v
}

func tipoTransacao(s string) string {
	p, _, _ := strings.Cut(s, " ")
	switch p {
	case "Acquired", "Traded":
		return "Troca"
	case "Waived":
		return "Dispensa"
	case "Signed":
		return "Assinatura"
	case "Re-signed", "Exercised", "Guaranteed":
		return "Renovação"
	case "Converted":
		return "Conversão de contrato"
	case "Claimed":
		return "Recolhido da dispensa"
	case "Hired", "Fired", "Named":
		return "Comissão técnica"
	}
	return "Outra"
}

// frases separa as notas de um mesmo texto sem quebrar abreviações como "Jr.".
func frases(s string) []string {
	var v []string
	ini := 0
	verbos := []string{"Acquired", "Traded", "Waived", "Signed", "Re-signed", "Exercised", "Guaranteed", "Converted", "Claimed", "Hired", "Fired", "Named", "Placed", "Assigned", "Announced", "Recalled", "Released", "Declined"}
	for i := 1; i+2 < len(s); i++ {
		if s[i] != '.' || s[i+1] != ' ' {
			continue
		}
		for _, b := range verbos {
			if strings.HasPrefix(s[i+2:], b+" ") {
				v = append(v, strings.TrimSpace(s[ini:i+1]))
				ini = i + 2
				break
			}
		}
	}
	return append(v, strings.TrimSpace(s[ini:]))
}

// lerTransacoes usa o arquivo da própria temporada; na falta dele, o da
// seguinte, que cobre o ano civil. Só entram datas de julho a junho.
func lerTransacoes(bruto string, temporada int, eq map[int64]*Equipe, nomes map[string]int64) ([]Transacao, error) {
	cod := map[string]int64{}
	for _, e := range eq {
		cod[Normalizar(e.Nome)] = e.ID
	}
	de, ate := dataAno(temporada, "-07-01"), dataAno(temporada+1, "-06-30")
	var v []Transacao
	var err error
	t := TabelaFonte{Chave: "transacoes"}
	for _, k := range []int{temporada, temporada + 1} {
		err = Percorrer(filepath.Join(bruto, t.Arquivo(k)), []string{"transaction_date", "team_display_name", "description"}, func(x Linha) {
			d := instante(x, "transaction_date")
			if len(d) < 10 || d[:10] < de || d[:10] > ate {
				return
			}
			nm := Normalizar(x.S("team_display_name"))
			if cod[nm] == 0 && strings.HasSuffix(nm, " clippers") {
				nm = map[bool]string{true: "la clippers", false: "los angeles clippers"}[cod["la clippers"] != 0]
			}
			for _, f := range frases(x.S("description")) {
				txt := " " + Normalizar(f) + " "
				var ps []string
				for n, p := range nomes {
					if strings.Contains(n, " ") && strings.Contains(txt, " "+n+" ") {
						ps = append(ps, itoa(p))
					}
				}
				sort.Strings(ps)
				v = append(v, Transacao{Data: d[:10], Time: cod[nm], Tipo: tipoTransacao(f), Texto: f, PIDs: strings.Join(ps, ",")})
			}
		})
		if len(v) > 0 {
			break
		}
	}
	sort.SliceStable(v, func(a, b int) bool { return v[a].Data > v[b].Data })
	return v, err
}
