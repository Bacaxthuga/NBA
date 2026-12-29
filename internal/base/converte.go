package base

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
)

// TabelaFonte descreve um arquivo publicado pela fonte por temporada.
type TabelaFonte struct {
	Chave     string // nome curto usado no manifesto
	Caminho   string // pasta/arquivo sem _ANO.parquet
	Desde     int    // primeira temporada (ano de início) em que a fonte publica
	Essencial bool
}

const FonteURL = "https://github.com/sportsdataverse/sportsdataverse-data/releases/download/"
const FonteNome = "sportsdataverse-data (NBA Stats e boletins oficiais da NBA)"

var Tabelas = []TabelaFonte{
	{"calendario", "nba_stats_schedules/nba_schedule", 1996, true},
	{"boxscores", "nba_stats_player_boxscores/player_boxscores", 1996, true},
	{"times", "nba_stats_team_game_logs/team_game_logs", 1996, true},
	{"registros", "nba_stats_player_game_logs/player_game_logs", 1996, true},
	{"lances", "nba_stats_pbp/nba_play_by_play", 1996, true},
	{"posses", "nba_stats_possessions/nba_possessions", 1996, true},
	{"horarios", "espn_nba_schedules/nba_schedule", 2001, false},
	{"elencos", "nba_stats_rosters/rosters", 1996, false},
	{"cadastro", "espn_nba_player_core/player_core", 1996, false},
	{"ligacao", "nba_crosswalk/nba_player_crosswalk", 2001, false},
	{"classificacao", "nba_stats_standings/standings", 1996, false},
	{"impacto", "nba_player_impact/nba_player_impact", 1996, false},
	{"lesoes", "nba_stats_injury_report/injury_report", 2018, false},
	{"arbitros", "nba_stats_officials/officials", 1996, false},
	{"tecnicos", "nba_stats_coaches/coaches", 1996, false},
	{"draft", "nba_stats_draft/draft", 1996, false},
	{"confrontos", "nba_stats_game_matchups/game_matchups", 2017, false},
}

func (t TabelaFonte) Arquivo(temporada int) string {
	return fmt.Sprintf("%s_%d.parquet", strings.ReplaceAll(t.Chave, "/", "_"), temporada+1)
}
func (t TabelaFonte) URL(temporada int) string {
	return fmt.Sprintf("%s%s_%d.parquet", FonteURL, t.Caminho, temporada+1)
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func dataAno(a int, r string) string { return strconv.Itoa(a) + r }

// grupo reúne os arquivos que formam uma mesma tabela do aplicativo.
func grupo(chave string) string { g, _, _ := strings.Cut(chave, "/"); return g }

func segundos(s string) int32 {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "PT") {
		s = strings.TrimSuffix(strings.TrimPrefix(s, "PT"), "S")
		s = strings.Replace(s, "M", ":", 1)
	}
	m, seg, ok := strings.Cut(s, ":")
	if !ok {
		return 0
	}
	a, _ := strconv.ParseFloat(m, 64)
	b, _ := strconv.ParseFloat(seg, 64)
	return int32(math.Round(a*60 + b))
}

func dataISO(s string) string {
	if len(s) >= 10 && s[4] == '-' {
		return s[:10]
	}
	if n, err := strconv.Atoi(s); err == nil && n > 0 && n < 60000 { // DATE em dias
		return time.Unix(int64(n)*86400, 0).UTC().Format("2006-01-02")
	}
	for _, f := range []string{"JAN 02, 2006", "Jan 02, 2006", "Jan 2, 2006"} {
		if t, err := time.Parse(f, titulo(s)); err == nil {
			return t.Format("2006-01-02")
		}
	}
	return ""
}

func titulo(s string) string {
	if len(s) < 3 {
		return s
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:3]) + s[3:]
}

func instante(l Linha, c string) string {
	v, ok := l.val(c)
	if !ok {
		return ""
	}
	s := l.S(c)
	if len(s) >= 16 && s[4] == '-' {
		return strings.Replace(s[:16], "T", " ", 1)
	}
	if n := v.Int64(); n > 1e12 {
		for n > 4e12 { // micro ou nanossegundos
			n /= 1000
		}
		return time.UnixMilli(n).UTC().Format("2006-01-02 15:04")
	}
	return ""
}

func alturaCm(s string) float64 {
	p, r, ok := strings.Cut(s, "-")
	if !ok {
		return 0
	}
	a, _ := strconv.ParseFloat(p, 64)
	b, _ := strconv.ParseFloat(r, 64)
	return math.Round((a*12+b)*2.54*10) / 10
}

// Converter lê os arquivos brutos de uma temporada e grava as tabelas do
// aplicativo em destino. Falha sem tocar no destino se um item essencial
// estiver ausente, vazio ou incoerente. O avanço é descrito por etapa.
func Converter(bruto, destino string, temporada int, etapa func(string)) (Manifesto, error) {
	passo := func(n int, o string) { etapa(fmt.Sprintf("Convertendo, etapa %d de 6: %s", n, o)) }
	m := Manifesto{Temporada: temporada, Fonte: FonteNome, GeradoEm: time.Now().UTC().Format(time.RFC3339),
		Linhas: map[string]int{}, Origem: map[string]string{}, Avisos: []string{}, Ausentes: []string{}}
	cam := map[string]string{}
	var falta []string
	veio := map[string]bool{}
	for _, t := range Tabelas {
		c := filepath.Join(bruto, t.Arquivo(temporada))
		if _, err := os.Stat(c); err != nil {
			if t.Essencial {
				return m, fmt.Errorf("falta %s", t.Arquivo(temporada))
			}
			falta = append(falta, grupo(t.Chave))
			continue
		}
		veio[grupo(t.Chave)] = true
		cam[t.Chave] = c
		m.Origem[t.Chave] = t.URL(temporada)
	}
	for _, g := range falta {
		if !veio[g] && !slices.Contains(m.Ausentes, g) {
			m.Ausentes = append(m.Ausentes, g)
		}
	}
	opcional := func(chave string, cols []string, f func(Linha)) {
		if c := cam[chave]; c != "" {
			if err := Percorrer(c, cols, f); err != nil {
				m.Avisos = append(m.Avisos, err.Error())
				m.Ausentes = append(m.Ausentes, chave)
			}
		}
	}

	// Jogos: calendário, com placar conferido pelos registros coletivos.
	jogos := map[string]*Jogo{}
	eq := map[int64]*Equipe{}
	passo(1, "jogos")
	if err := Percorrer(cam["calendario"], []string{"game_id", "game_date", "home_team_id", "away_team_id"}, func(l Linha) {
		id := l.S("game_id")
		fase := FaseDoJogo(id)
		if fase == "" || l.I("home_team_id") == 0 || l.I("away_team_id") == 0 {
			return
		}
		j := &Jogo{ID: id, Fase: fase, Data: dataISO(l.S("game_date")), Casa: l.I("home_team_id"), Fora: l.I("away_team_id")}
		if l.Tem("home_pts") && l.Tem("away_pts") {
			j.PC, j.PF = l.I32("home_pts"), l.I32("away_pts")
		}
		jogos[id] = j
		for _, p := range []string{"home", "away"} {
			eq[l.I(p+"_team_id")] = &Equipe{ID: l.I(p + "_team_id"), Sigla: l.S(p + "_team_abbreviation"), Nome: l.S(p + "_team_name")}
		}
	}); err != nil {
		return m, err
	}
	porData := map[string]*Jogo{}
	for _, j := range jogos {
		porData[j.Data+Normalizar(eq[j.Casa].Nome)] = j
	}
	opcional("horarios", []string{"date", "game_date", "home_display_name"}, func(l Linha) {
		if j := porData[dataISO(l.S("game_date"))+Normalizar(l.S("home_display_name"))]; j != nil {
			j.Inicio = l.S("date")
		}
	})
	timePts := map[string]map[int64]int32{}
	wl := map[string]bool{}
	if err := Percorrer(cam["times"], []string{"game_id", "team_id", "pts"}, func(l Linha) {
		id := l.S("game_id")
		if timePts[id] == nil {
			timePts[id] = map[int64]int32{}
		}
		timePts[id][l.I("team_id")] = l.I32("pts")
		if l.S("wl") != "" {
			wl[id] = true
		}
	}); err != nil {
		return m, err
	}

	// Atuações.
	var atu []Atuacao
	vistos := map[string]int{}
	dup, foraDoJogo := 0, 0
	passo(2, "box scores")
	if err := Percorrer(cam["boxscores"], []string{"game_id", "person_id", "team_id", "minutes", "points"}, func(l Linha) {
		id, pid, tm := l.S("game_id"), l.I("person_id"), l.I("team_id")
		j := jogos[id]
		if j == nil || pid == 0 {
			return
		}
		if tm != j.Casa && tm != j.Fora { // vínculo impossível: fica fora até validação
			foraDoJogo++
			return
		}
		k := id + "/" + strconv.FormatInt(pid, 10)
		if _, ok := vistos[k]; ok {
			dup++
			return
		}
		vistos[k] = len(atu)
		atu = append(atu, Atuacao{Jogo: id, PID: pid, Time: tm, Nome: strings.TrimSpace(l.S("first_name") + " " + l.S("family_name")),
			Titular: l.S("position") != "", Pos: l.S("position"), Seg: segundos(l.S("minutes")),
			FGM: l.I32("field_goals_made"), FGA: l.I32("field_goals_attempted"), FG3M: l.I32("three_pointers_made"), FG3A: l.I32("three_pointers_attempted"),
			FTM: l.I32("free_throws_made"), FTA: l.I32("free_throws_attempted"), ORB: l.I32("rebounds_offensive"), DRB: l.I32("rebounds_defensive"),
			AST: l.I32("assists"), STL: l.I32("steals"), BLK: l.I32("blocks"), TOV: l.I32("turnovers"), PF: l.I32("fouls_personal"),
			PTS: l.I32("points"), PM: l.I32("plus_minus_points"), DNP: l.S("comment")})
	}); err != nil {
		return m, err
	}
	// Jogo sem box score: reconstrói pelos registros individuais, se existirem.
	comBox := map[string]bool{}
	for i := range atu {
		comBox[atu[i].Jogo] = true
	}
	nomes := map[int64]string{}
	recon := map[string]bool{}
	_ = Percorrer(cam["registros"], []string{"game_id", "player_id", "team_id", "min", "pts"}, func(l Linha) {
		id, pid := l.S("game_id"), l.I("player_id")
		nomes[pid] = l.S("player_name")
		if j := jogos[id]; j != nil && !comBox[id] && (l.I("team_id") == j.Casa || l.I("team_id") == j.Fora) {
			recon[id] = true
			atu = append(atu, Atuacao{Jogo: id, PID: pid, Time: l.I("team_id"), Nome: l.S("player_name"), Seg: l.I32("min") * 60,
				FGM: l.I32("fgm"), FGA: l.I32("fga"), FG3M: l.I32("fg3m"), FG3A: l.I32("fg3a"), FTM: l.I32("ftm"), FTA: l.I32("fta"),
				ORB: l.I32("oreb"), DRB: l.I32("dreb"), AST: l.I32("ast"), STL: l.I32("stl"), BLK: l.I32("blk"), TOV: l.I32("tov"),
				PF: l.I32("pf"), PTS: l.I32("pts"), PM: l.I32("plus_minus")})
		}
	})
	for i := range atu {
		if n := nomes[atu[i].PID]; n != "" {
			atu[i].Nome = n
		}
	}
	if dup > 0 {
		m.Avisos = append(m.Avisos, fmt.Sprintf("%d atuações duplicadas descartadas", dup))
	}
	if foraDoJogo > 0 {
		m.Avisos = append(m.Avisos, fmt.Sprintf("%d atuações com equipe que não disputou o jogo foram excluídas", foraDoJogo))
	}
	if len(recon) > 0 {
		m.Avisos = append(m.Avisos, fmt.Sprintf("%d jogo(s) reconstruídos pelos registros individuais (sem titulares)", len(recon)))
	}

	// Placar e prorrogações.
	soma := map[string]map[int64]int32{}
	seg := map[string]int32{}
	for i := range atu {
		a := &atu[i]
		if soma[a.Jogo] == nil {
			soma[a.Jogo] = map[int64]int32{}
		}
		soma[a.Jogo][a.Time] += a.PTS
		seg[a.Jogo] += a.Seg
	}
	maxPer := map[string]int32{}

	// Lances e arremessos.
	type bruta struct {
		ord             int64
		l               Lance
		fg              bool
		mk              bool
		x, y, dist, val int32
		loc             bool
		sc              bool
	}
	porJogo := map[string][]bruta{}
	passo(3, "lances e arremessos")
	if err := Percorrer(cam["lances"], []string{"game_id", "order_index", "clock", "period", "person_id", "is_field_goal"}, func(l Linha) {
		id := l.S("game_id")
		if jogos[id] == nil {
			return
		}
		b := bruta{ord: l.I("order_index"), fg: l.I("is_field_goal") == 1, mk: l.S("shot_result") == "Made",
			x: l.I32("x_legacy"), y: l.I32("y_legacy"), dist: l.I32("shot_distance"), val: l.I32("shot_value"),
			l: Lance{Jogo: id, N: l.I32("action_number"), Per: l.I32("period"), Rel: segundos(l.S("clock")), Time: l.I("team_id"), PID: l.I("person_id"),
				Tipo: l.S("event_type"), Sub: l.S("sub_type"), Desc: strings.Join(strings.Fields(l.S("description")), " ")}}
		b.loc = b.x != 0 || b.y != 0
		if l.I("score_home")+l.I("score_away") > 0 {
			b.sc, b.l.PC, b.l.PF = true, l.I32("score_home"), l.I32("score_away")
		}
		if b.l.Per > maxPer[id] {
			maxPer[id] = b.l.Per
		}
		porJogo[id] = append(porJogo[id], b)
	}); err != nil {
		return m, err
	}
	var lances []Lance
	var arr []Arremesso
	ids := make([]string, 0, len(jogos))
	for id := range jogos {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(a, b int) bool {
		x, y := jogos[ids[a]], jogos[ids[b]]
		if x.Data != y.Data {
			return x.Data < y.Data
		}
		return x.ID < y.ID
	})
	divArr := 0
	fga := map[string]int32{}
	for i := range atu {
		fga[atu[i].Jogo] += atu[i].FGA
	}
	for _, id := range ids {
		bs := porJogo[id]
		sort.SliceStable(bs, func(a, b int) bool { return bs[a].ord < bs[b].ord })
		var pc, pf, n int32
		for _, b := range bs {
			antesC, antesF := pc, pf
			if b.sc && b.l.PC >= pc && b.l.PF >= pf {
				pc, pf = b.l.PC, b.l.PF
			}
			b.l.PC, b.l.PF = pc, pf
			lances = append(lances, b.l)
			if b.fg && b.l.PID != 0 {
				n++
				mg := antesC - antesF
				if b.l.Time == jogos[id].Fora {
					mg = -mg
				}
				zona := ZonaDe(int(b.x), int(b.y), int(b.val), b.loc)
				if !b.loc && b.dist == 0 { // a fonte antiga não localiza bandejas e enterradas
					t := strings.ToLower(b.l.Sub + " " + b.l.Desc)
					if b.val == 2 && (strings.Contains(t, "layup") || strings.Contains(t, "dunk") || strings.Contains(t, "tip")) {
						zona = ZRestrita
					}
				}
				arr = append(arr, Arremesso{Jogo: id, PID: b.l.PID, Time: b.l.Time, Per: b.l.Per, Rel: b.l.Rel, X: b.x, Y: b.y, Dist: b.dist,
					Val: b.val, Made: b.mk, Tipo: b.l.Sub, Zona: zona, Marg: mg, Loc: b.loc})
			}
		}
		if n != fga[id] {
			divArr++
		}
	}
	if divArr > 0 {
		m.Avisos = append(m.Avisos, fmt.Sprintf("%d jogo(s) com número de arremessos diferente do box score", divArr))
	}

	// Conferências por jogo.
	var js []Jogo
	divPts, divMin := 0, 0
	for _, id := range ids {
		j := jogos[id]
		s := soma[id]
		if s != nil {
			tp := timePts[id]
			if tp != nil {
				j.PC, j.PF = tp[j.Casa], tp[j.Fora]
			} else if j.PC == 0 {
				j.PC, j.PF = s[j.Casa], s[j.Fora]
			}
			j.Final = j.PC != j.PF && (tp == nil || wl[id])
			if s[j.Casa] != j.PC || s[j.Fora] != j.PF {
				divPts++
			}
			if maxPer[id] > 4 {
				j.Pror = maxPer[id] - 4
			} else if seg[id] > 2*(240+12)*60 {
				j.Pror = int32(math.Round(float64(seg[id]-2*240*60) / (2 * 25 * 60)))
			}
			if d := seg[id] - 2*(240+25*j.Pror)*60; d > 120 || d < -120 {
				divMin++
			}
			if j.Data > m.DadosAte && j.Final {
				m.DadosAte = j.Data
			}
		}
		js = append(js, *j)
	}
	if divPts > 0 {
		m.Avisos = append(m.Avisos, fmt.Sprintf("%d jogo(s) em que a soma dos jogadores difere do placar", divPts))
	}
	if divMin > 0 {
		m.Avisos = append(m.Avisos, fmt.Sprintf("%d jogo(s) com soma de minutos fora de 240 + 25 por prorrogação (tolerância de 1 min por equipe)", divMin))
	}

	// Posses.
	var pos []Posse
	passo(4, "posses")
	if err := Percorrer(cam["posses"], []string{"game_id", "period", "offense_team_id", "points", "off_player_5", "def_player_5"}, func(l Linha) {
		id := l.S("game_id")
		if jogos[id] == nil {
			return
		}
		pos = append(pos, Posse{Jogo: id, Per: l.I32("period"), Ord: l.I32("start_order_index"), Ini: l.I32("change_clock"), Fim: l.I32("end_seconds_remaining"),
			Atk: l.I("offense_team_id"), Def: l.I("defense_team_id"), Pts: l.I32("points"), Vale: l.B("count_as_possession"),
			Orig: l.S("possession_start_type"), Font: l.S("lineup_source"), Trans: l.B("is_transition"), Lixo: l.B("is_garbage_time"),
			O1: l.I("off_player_1"), O2: l.I("off_player_2"), O3: l.I("off_player_3"), O4: l.I("off_player_4"), O5: l.I("off_player_5"),
			D1: l.I("def_player_1"), D2: l.I("def_player_2"), D3: l.I("def_player_3"), D4: l.I("def_player_4"), D5: l.I("def_player_5")})
	}); err != nil {
		return m, err
	}
	sort.SliceStable(pos, func(a, b int) bool {
		if pos[a].Jogo != pos[b].Jogo {
			return pos[a].Jogo < pos[b].Jogo
		}
		if pos[a].Per != pos[b].Per {
			return pos[a].Per < pos[b].Per
		}
		return pos[a].Ord < pos[b].Ord
	})
	// A posse dura até a troca seguinte; a última vai até o fim do período.
	for i := range pos {
		if i+1 < len(pos) && pos[i+1].Jogo == pos[i].Jogo && pos[i+1].Per == pos[i].Per {
			pos[i].Fim = min(pos[i].Ini, pos[i+1].Ini)
		} else {
			pos[i].Fim = 0
		}
	}

	if c, d := conferirQuintetos(pos, atu, lances); c+d > 0 {
		if c > 0 {
			m.Avisos = append(m.Avisos, fmt.Sprintf("%d jogo(s) tiveram quintetos corrigidos pelos minutos oficiais", c))
		}
		if d > 0 {
			m.Avisos = append(m.Avisos, fmt.Sprintf("%d jogo(s) com minutos em quadra que divergem do box score", d))
		}
	}

	// Cadastro dos jogadores, ligando a posição detalhada da ESPN.
	espn := map[int64]int64{}
	passo(5, "elencos, boletins e demais")
	opcional("ligacao", []string{"espn_athlete_id", "nba_player_id"}, func(l Linha) {
		if l.I("nba_player_id") > 0 {
			espn[l.I("espn_athlete_id")] = l.I("nba_player_id")
		}
	})
	detalhe := map[int64]string{}
	extra := map[int64][3]string{}
	porNome := map[string]int64{}
	for i := range atu {
		porNome[Normalizar(atu[i].Nome)] = atu[i].PID
	}
	opcional("cadastro", []string{"athlete_id", "position_abbreviation", "full_name"}, func(l Linha) {
		pid := espn[l.I("athlete_id")]
		if pid == 0 {
			pid = porNome[Normalizar(l.S("full_name"))]
		}
		if pid == 0 {
			return
		}
		if p := l.S("position_abbreviation"); len(p) == 2 && p != "NA" {
			detalhe[pid] = p
		} else if p == "C" {
			detalhe[pid] = "C"
		}
		cid := l.S("birth_city")
		if e := l.S("birth_state"); e != "" && cid != "" {
			cid += ", " + e
		}
		extra[pid] = [3]string{l.S("birth_country"), cid, dataISO(l.S("date_of_birth"))}
	})
	jog := map[int64]*Jogador{}
	opcional("elencos", []string{"player_id", "position", "height"}, func(l Linha) {
		pid := l.I("player_id")
		p := l.S("position")
		if p == "NaN" {
			p = ""
		}
		peso, _ := strconv.ParseFloat(l.S("weight"), 64)
		jog[pid] = &Jogador{PID: pid, Nome: l.S("player"), Time: l.I("team_id"), Pos: p, Camisa: l.S("num"), Altura: alturaCm(l.S("height")),
			Peso: math.Round(peso*0.45359237*10) / 10, Nasc: dataISO(l.S("birth_date")), Origem: l.S("school"), Exp: l.S("exp"), Aquisicao: l.S("how_acquired")}
	})
	for i := range atu {
		if jog[atu[i].PID] == nil {
			jog[atu[i].PID] = &Jogador{PID: atu[i].PID, Nome: atu[i].Nome, Time: atu[i].Time}
		}
	}
	var cad []Jogador
	for pid, j := range jog {
		j.PosDet = detalhe[pid]
		if e, ok := extra[pid]; ok {
			j.Pais = e[0]
			if j.Origem == "" {
				j.Origem = e[1]
			}
			if j.Nasc == "" {
				j.Nasc = e[2]
			}
		}
		if j.Pos == "" {
			j.Pos = map[string]string{"PG": "G", "SG": "G", "SF": "F", "PF": "F", "C": "C"}[j.PosDet]
		}
		cad = append(cad, *j)
	}
	sort.Slice(cad, func(a, b int) bool { return cad[a].PID < cad[b].PID })

	opcional("classificacao", []string{"team_id", "conference", "division"}, func(l Linha) {
		if e := eq[l.I("team_id")]; e != nil {
			e.Conf, e.Div = l.S("conference"), l.S("division")
		}
	})
	var eqs []Equipe
	for _, e := range eq {
		eqs = append(eqs, *e)
	}
	sort.Slice(eqs, func(a, b int) bool { return eqs[a].Sigla < eqs[b].Sigla })

	var imp []Impacto
	opcional("impacto", []string{"player_id", "season_type", "adj_rapm", "bpm"}, func(l Linha) {
		f := Regular
		if strings.HasPrefix(l.S("season_type"), "Play") {
			f = Playoff
		}
		imp = append(imp, Impacto{PID: l.I("player_id"), Fase: f, ORAPM: l.F("o_adj_rapm"), DRAPM: l.F("d_adj_rapm"), RAPM: l.F("adj_rapm"),
			OBPM: l.F("obpm"), DBPM: l.F("dbpm"), BPM: l.F("bpm"), WAR: l.F("war"), Posses: l.F("off_poss") + l.F("def_poss")})
	})

	// Boletins: guarda só as mudanças de situação de cada jogador em cada jogo.
	var les []Lesao
	opcional("lesoes", []string{"report_datetime", "game_date", "person_id", "current_status"}, func(l Linha) {
		if l.S("current_status") == "" || l.I("person_id") == 0 {
			return
		}
		n := l.S("report_player_name")
		if s, p, ok := strings.Cut(n, ", "); ok {
			n = p + " " + s
		}
		les = append(les, Lesao{Em: instante(l, "report_datetime"), Data: dataISO(l.S("game_date")), Jogo: l.S("game_id"), Time: l.I("team_id"),
			PID: l.I("person_id"), Nome: n, Status: l.S("current_status"), Motivo: l.S("reason")})
	})
	sort.SliceStable(les, func(a, b int) bool {
		if les[a].Data != les[b].Data {
			return les[a].Data < les[b].Data
		}
		if les[a].PID != les[b].PID {
			return les[a].PID < les[b].PID
		}
		return les[a].Em < les[b].Em
	})
	k := 0
	for i := range les {
		if k > 0 && les[k-1].Data == les[i].Data && les[k-1].PID == les[i].PID && les[k-1].Status == les[i].Status {
			continue
		}
		les[k] = les[i]
		k++
	}
	les = les[:k]

	var ofs []Oficial
	opcional("arbitros", []string{"game_id", "official_id"}, func(l Linha) {
		if jogos[l.S("game_id")] != nil {
			ofs = append(ofs, Oficial{l.S("game_id"), l.I("official_id"), l.S("first_name") + " " + l.S("last_name")})
		}
	})
	var tec []Tecnico
	opcional("tecnicos", []string{"team_id", "coach_id"}, func(l Linha) {
		tec = append(tec, Tecnico{l.I("team_id"), l.I("coach_id"), l.S("coach_name"), l.S("coach_type")})
	})
	var dr []Escolha
	opcional("draft", []string{"person_id", "overall_pick"}, func(l Linha) {
		dr = append(dr, Escolha{l.I("person_id"), l.S("player_name"), int32(temporada), l.I32("round_number"), l.I32("overall_pick"), l.I("team_id"), l.S("organization")})
	})
	cf := map[[2]int64]*Confronto{}
	opcional("confrontos", []string{"off_person_id", "def_person_id", "partial_possessions"}, func(l Linha) {
		if l.I("season_type_id") != 2 {
			return
		}
		ch := [2]int64{l.I("off_person_id"), l.I("def_person_id")}
		c := cf[ch]
		if c == nil {
			c = &Confronto{Atk: ch[0], Def: ch[1]}
			cf[ch] = c
		}
		c.Jogos++
		c.Posses += l.F("partial_possessions")
		c.Pts += l.I32("player_points")
		c.FGM += l.I32("matchup_field_goals_made")
		c.FGA += l.I32("matchup_field_goals_attempted")
		c.FG3M += l.I32("matchup_three_pointers_made")
		c.FG3A += l.I32("matchup_three_pointers_attempted")
		c.AST += l.I32("matchup_assists")
		c.TOV += l.I32("matchup_turnovers")
		c.BLK += l.I32("matchup_blocks")
	})
	var cfs []Confronto
	for _, c := range cf {
		if c.Posses >= 3 {
			cfs = append(cfs, *c)
		}
	}
	sort.Slice(cfs, func(a, b int) bool {
		if cfs[a].Atk != cfs[b].Atk {
			return cfs[a].Atk < cfs[b].Atk
		}
		return cfs[a].Posses > cfs[b].Posses
	})

	jds, rst, esf := lerJogadas(opcional), lerRastreio(opcional), lerEsforco(opcional, jogos)
	nomesPID := map[string]int64{}
	for i := range cad {
		nomesPID[Normalizar(cad[i].Nome)] = cad[i].PID
	}
	tra, err := lerTransacoes(bruto, temporada, eq, nomesPID)
	if len(tra) > 0 {
		m.Origem["transacoes"] = FonteURL + "espn_nba_transactions/"
		m.Ausentes = slices.DeleteFunc(m.Ausentes, func(s string) bool { return s == "transacoes" })
	} else if err != nil && !slices.Contains(m.Ausentes, "transacoes") {
		m.Ausentes = append(m.Ausentes, "transacoes")
	}

	if len(atu) == 0 || len(arr) == 0 || len(pos) == 0 {
		return m, fmt.Errorf("a fonte respondeu sem atuações, arremessos ou posses para %s", NomeTemporada(temporada))
	}
	novo := destino + ".novo"
	os.RemoveAll(novo)
	if err := os.MkdirAll(novo, 0o755); err != nil {
		return m, err
	}
	g := func(nome string, n int, err error) error {
		m.Linhas[nome] = n
		return err
	}
	p := func(n string) string { return filepath.Join(novo, n+".parquet") }
	passo(6, "gravação e conferência")
	for _, err := range []error{
		g("jogos", len(js), Gravar(p("jogos"), js)), g("atuacoes", len(atu), Gravar(p("atuacoes"), atu)),
		g("arremessos", len(arr), Gravar(p("arremessos"), arr)), g("posses", len(pos), Gravar(p("posses"), pos)),
		g("lances", len(lances), Gravar(p("lances"), lances)), g("jogadores", len(cad), Gravar(p("jogadores"), cad)),
		g("equipes", len(eqs), Gravar(p("equipes"), eqs)), g("impacto", len(imp), Gravar(p("impacto"), imp)),
		g("lesoes", len(les), Gravar(p("lesoes"), les)), g("arbitros", len(ofs), Gravar(p("arbitros"), ofs)),
		g("tecnicos", len(tec), Gravar(p("tecnicos"), tec)), g("draft", len(dr), Gravar(p("draft"), dr)),
		g("confrontos", len(cfs), Gravar(p("confrontos"), cfs)),
		g("jogadas", len(jds), Gravar(p("jogadas"), jds)), g("rastreio", len(rst), Gravar(p("rastreio"), rst)),
		g("esforco", len(esf), Gravar(p("esforco"), esf)), g("transacoes", len(tra), Gravar(p("transacoes"), tra)), GravarJSON(filepath.Join(novo, "manifesto.json"), m),
	} {
		if err != nil {
			os.RemoveAll(novo)
			return m, err
		}
	}
	if err := impedirPerda(destino, m); err != nil {
		os.RemoveAll(novo)
		return m, err
	}
	return m, Trocar(novo, destino)
}

// impedirPerda recusa uma base nova que tenha menos cobertura que a atual.
func impedirPerda(destino string, novo Manifesto) error {
	ant, err := LerManifesto(destino)
	if err != nil {
		return nil
	}
	for _, t := range []string{"atuacoes", "arremessos", "posses"} {
		if novo.Linhas[t] < ant.Linhas[t]*98/100 {
			return fmt.Errorf("a nova versão tem menos %s que a atual (%d contra %d); a base anterior foi mantida", t, novo.Linhas[t], ant.Linhas[t])
		}
	}
	return nil
}

// Trocar substitui uma pasta mantendo a anterior até a troca terminar.
func Trocar(novo, destino string) error {
	velho := destino + ".anterior"
	os.RemoveAll(velho)
	if _, err := os.Stat(destino); err == nil {
		if err := os.Rename(destino, velho); err != nil {
			return err
		}
	}
	if err := os.Rename(novo, destino); err != nil {
		os.Rename(velho, destino)
		return err
	}
	return os.RemoveAll(velho)
}
