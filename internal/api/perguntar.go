package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"quadranba/internal/base"
	"quadranba/internal/motor"
)

type metPerg struct {
	id, nome string
	termos   []string
	modo     string
	menor    bool
	min      float64
}

var metsPerg = []metPerg{
	{"fg3", "3P%", []string{"aproveitamento de 3", "aproveitamento de tres", "porcentagem de 3", "melhores arremessadores de 3", "melhor aproveitamento do perimetro", "3p"}, "jogo", false, 0},
	{"fg3m", "Cestas de 3", []string{"cestas de 3", "bolas de 3", "bolas de tres", "cestas de tres", "do perimetro", "triplas"}, "jogo", false, 0},
	{"ts", "TS%", []string{"true shooting", "ts", "eficiente", "eficientes", "eficiencia"}, "jogo", false, 0},
	{"usg", "Uso", []string{"uso", "usage"}, "jogo", false, 0},
	{"astp", "AST%", []string{"ast%", "porcentagem de assistencias"}, "jogo", false, 0},
	{"td", "Triplos-duplos", []string{"triplo duplo", "triplos duplos", "triple double"}, "total", false, 0},
	{"dd", "Duplos-duplos", []string{"duplo duplo", "duplos duplos", "double double"}, "total", false, 0},
	{"ast", "Assistências", []string{"assistencia", "assistencias", "garcom"}, "jogo", false, 0},
	{"orb", "Rebotes ofensivos", []string{"rebotes ofensivos", "rebote ofensivo"}, "jogo", false, 0},
	{"reb", "Rebotes", []string{"rebote", "rebotes", "reboteiro", "reboteiros"}, "jogo", false, 0},
	{"stl", "Roubos", []string{"roubo", "roubos", "roubadas"}, "jogo", false, 0},
	{"blk", "Tocos", []string{"toco", "tocos", "bloqueio", "bloqueios"}, "jogo", false, 0},
	{"tov", "Erros", []string{"turnover", "turnovers", "desperdicios", "perdas de bola"}, "jogo", false, 0},
	{"ft", "FT%", []string{"aproveitamento de lances livres", "lance livre", "lances livres"}, "jogo", false, 0},
	{"drtg", "DRtg", []string{"rating defensivo", "drtg", "melhor defesa", "defensores"}, "jogo", true, 0},
	{"ortg", "ORtg", []string{"rating ofensivo", "ortg"}, "jogo", false, 0},
	{"net", "Net Rating", []string{"net rating", "saldo por 100"}, "jogo", false, 0},
	{"min", "Minutos", []string{"minutos por jogo", "jogam mais", "mais tempo em quadra"}, "jogo", false, 0},
	{"rapm", "RAPM", []string{"rapm", "impacto"}, "jogo", false, 0},
	{"pts", "Pontos", []string{"ponto", "pontos", "cestinha", "cestinhas", "pontuador", "pontuadores", "pontuam"}, "jogo", false, 0},
}

var (
	reTop  = regexp.MustCompile(`\b(?:top|os|as|quais os|quais as|liste)\s+(\d{1,2})\b`)
	reIda  = regexp.MustCompile(`(?:ate|abaixo de|menos de|sub)\s*-?\s*(\d{2})\s*(?:anos)?`)
	reIdaM = regexp.MustCompile(`(?:acima de|mais de|a partir de)\s+(\d{2})\s+anos`)
	reMin  = regexp.MustCompile(`(?:pelo menos|no minimo|minimo de|mais de|ao menos)\s+(\d{1,4})\s+(minutos|jogos|partidas|tentativas|arremessos|bolas)`)
	reAno  = regexp.MustCompile(`\b(19\d\d|20\d\d)\s?(\d{2,4})?\b`)
	reUlt  = regexp.MustCompile(`ultim[oa]s\s+(5|10|15|20)\b`)
)

func contem(q string, ts []string) bool {
	for _, t := range ts {
		if strings.Contains(" "+q+" ", " "+t+" ") {
			return true
		}
	}
	return false
}

// perguntar interpreta perguntas de ranking por regras locais. Nada sai do
// computador e nenhum código é gerado.
func (a *App) perguntar(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
	var p struct {
		Pergunta string `json:"pergunta"`
	}
	if err := corpo(r, &p); err != nil {
		return nil, err
	}
	q := base.Normalizar(strings.NewReplacer("%", " ", "três", "3").Replace(p.Pergunta))
	var m *metPerg
	for i := range metsPerg {
		if contem(q, metsPerg[i].termos) {
			m = &metsPerg[i]
			break
		}
	}
	if m == nil {
		var ns []string
		for _, y := range metsPerg {
			ns = append(ns, y.nome)
		}
		return nil, ruim("Não reconheci o indicador. Posso responder rankings de: %s.", strings.Join(ns, ", "))
	}
	enten := []string{}
	if y := reAno.FindStringSubmatch(q); y != nil {
		n, _ := strconv.Atoi(y[1])
		if y[2] == "" && strings.Contains(q, "temporada de "+y[1]) {
			enten = append(enten, "interpretei "+y[1]+" como o início da temporada")
		}
		if n != t.Ano {
			nt, err := a.Acervo.Abrir(n)
			if err != nil {
				return nil, ruim("%s", err.Error())
			}
			t, x.Corte = nt, ""
		}
	}
	if y := reUlt.FindStringSubmatch(q); y != nil {
		x.Periodo, x.Base = "u"+y[1], "time"
	}
	if contem(q, []string{"playoffs", "playoff", "mata mata"}) {
		x.Fase = base.Playoff
	}
	if contem(q, []string{"em casa"}) {
		x.Periodo = "casa"
	} else if contem(q, []string{"fora de casa"}) {
		x.Periodo = "fora"
	}
	modo := m.modo
	if contem(q, []string{"por 36", "por 36 minutos"}) {
		modo = "p36"
	} else if contem(q, []string{"por 100", "por 100 posses"}) {
		modo = "p100"
	} else if contem(q, []string{"no total", "total de", "somados"}) {
		modo = "total"
	}
	n := 10
	if y := reTop.FindStringSubmatch(q); y != nil {
		n, _ = strconv.Atoi(y[1])
	}
	n = max(1, min(50, n))
	pos, posN := "", ""
	for _, y := range [][]string{{"G", "armador", "armadores", "ala armador", "alas armadores"}, {"C", "pivo", "pivos"}, {"F", "ala", "alas", "ala pivo", "alas pivos"}} {
		if contem(q, y[1:]) {
			pos, posN = y[0], y[1]
			break
		}
	}
	idMax, idMin := 0, 0
	if y := reIda.FindStringSubmatch(q); y != nil {
		idMax, _ = strconv.Atoi(y[1])
		if !strings.Contains(q, "ate ") {
			idMax-- // "abaixo de 25" e "sub-25" excluem 25
		}
	}
	if contem(q, []string{"jovens"}) && idMax == 0 {
		idMax = 23
	}
	if y := reIdaM.FindStringSubmatch(q); y != nil {
		idMin, _ = strconv.Atoi(y[1])
		idMax = 0
	}
	minM, minJ, minT := float64(minimo(t, x)), 0., 0.
	colT := map[string]string{"fg3": "fg3a", "ft": "fta"}[m.id]
	if colT == "" {
		colT = "fga"
	}
	if y := reMin.FindStringSubmatch(q); y != nil {
		v, _ := strconv.ParseFloat(y[1], 64)
		switch y[2] {
		case "minutos":
			minM = v
		case "jogos", "partidas":
			minJ = v
		default:
			minT = v
		}
	}
	tents := map[int64]float64{}
	if minT > 0 {
		for _, y := range t.Tabela(x, "total") {
			tents[y.PID], _ = y.V[colT].(float64)
		}
	}
	var time *base.Equipe
	for _, e := range t.Eq {
		ps := strings.Fields(base.Normalizar(e.Nome))
		if strings.Contains(q, base.Normalizar(e.Nome)) || contem(q, ps[len(ps)-1:]) {
			time = e
		}
	}
	menor := m.menor
	if contem(q, []string{"menos", "menor", "piores", "pior"}) && !reMin.MatchString(q) && !strings.Contains(q, "menos de") {
		menor = !menor
	}
	type l struct {
		motor.LinhaTabela
		x float64
	}
	var ls []l
	for _, y := range t.Tabela(x, modo) {
		v, ok := y.V[m.id].(float64)
		mt, _ := y.V["mint"].(float64)
		j, _ := y.V["j"].(float64)
		tent, _ := y.V["fg3a"].(float64)
		if !ok || mt < minM || j < minJ || (pos != "" && y.Pos != pos) || (idMax > 0 && (y.Idade > idMax || y.Idade == 0)) || y.Idade < idMin || (time != nil && y.Time != time.ID) || (minT > 0 && tents[y.PID] < minT) || (m.id == "fg3" && modo == "jogo" && minT == 0 && tent < 2) {
			continue
		}
		ls = append(ls, l{y, v})
	}
	sort.SliceStable(ls, func(i, j int) bool {
		if menor {
			return ls[i].x < ls[j].x
		}
		return ls[i].x > ls[j].x
	})
	out := []map[string]any{}
	for i, y := range ls[:min(n, len(ls))] {
		out = append(out, map[string]any{"n": i + 1, "pid": y.PID, "nome": y.Nome, "time": y.Time, "pos": y.Pos, "idade": y.Idade, "valor": y.x, "j": y.V["j"], "min": y.V["mint"]})
	}
	enten = append(enten, m.nome+" "+map[string]string{"jogo": "por jogo", "p36": "por 36 min", "p100": "por 100 posses", "total": "no total"}[modo])
	if posN != "" {
		enten = append(enten, "posição "+pos)
	}
	if idMax > 0 {
		enten = append(enten, fmt.Sprintf("até %d anos", idMax))
	}
	if idMin > 0 {
		enten = append(enten, fmt.Sprintf("a partir de %d anos", idMin))
	}
	if time != nil {
		enten = append(enten, time.Nome)
	}
	enten = append(enten, fmt.Sprintf("mínimo de %.0f minutos", minM))
	if minJ > 0 {
		enten = append(enten, fmt.Sprintf("mínimo de %.0f jogos", minJ))
	}
	if minT > 0 {
		enten = append(enten, fmt.Sprintf("mínimo de %.0f tentativas %s", minT, map[string]string{"fg3a": "de 3", "fta": "de lance livre", "fga": "de quadra"}[colT]))
	} else if m.id == "fg3" {
		enten = append(enten, "ao menos 2 tentativas de 3 por jogo")
	}
	enten = append(enten, x.Descrever(t))
	var txt strings.Builder
	fmt.Fprintf(&txt, "Pergunta: %s\nLeitura: %s\n", p.Pergunta, strings.Join(enten, "; "))
	for _, y := range out {
		fmt.Fprintf(&txt, "%d. %s (%s, %d anos): %.1f; %v jogos\n", y["n"], y["nome"], t.Eq[y["time"].(int64)].Sigla, y["idade"], y["valor"], y["j"])
	}
	return map[string]any{"linhas": out, "metrica": m.nome, "id": m.id, "entendi": enten, "amostra": len(ls), "ano": t.Ano, "texto": txt.String()}, nil
}

const enderecoOllama = "http://127.0.0.1:11434"

// modelosOllama lista os modelos de conversa instalados, com o preferido na frente.
func modelosOllama(base string) []string {
	c := &http.Client{Timeout: 1500 * time.Millisecond}
	r, err := c.Get(base + "/api/tags")
	if err != nil {
		return nil
	}
	defer r.Body.Close()
	var x struct {
		Models []struct {
			Name    string   `json:"name"`
			Cap     []string `json:"capabilities"` // ausente em versões antigas
			Details struct {
				Familia string `json:"family"`
			} `json:"details"`
		} `json:"models"`
	}
	if json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&x) != nil {
		return nil
	}
	pref, out := os.Getenv("QUADRA_OLLAMA_MODELO"), []string{}
	for _, m := range x.Models {
		if strings.Contains(m.Name, "embed") || strings.Contains(m.Details.Familia, "bert") || len(m.Cap) > 0 && !slices.Contains(m.Cap, "completion") {
			continue // só gera vetores, não conversa
		}
		if m.Name == pref || m.Name == pref+":latest" {
			out = append([]string{m.Name}, out...)
		} else {
			out = append(out, m.Name)
		}
	}
	return out
}

const instrucaoIA = "Você comenta estatísticas da NBA em português do Brasil. Use somente os números enviados. Se eles não bastarem, diga isso. Responda em até 120 palavras, em texto corrido, sem Markdown."

// enviarIA só transmite com confirmação explícita e exatamente o texto mostrado.
func (a *App) enviarIA(r *http.Request) (any, error) {
	var p struct {
		Destino    string `json:"destino"`
		Modelo     string `json:"modelo"`
		Texto      string `json:"texto"`
		Confirmado bool   `json:"confirmado"`
	}
	if err := corpo(r, &p); err != nil {
		return nil, err
	}
	if !p.Confirmado || len(p.Texto) == 0 || len(p.Texto) > 20000 {
		return nil, ruim("Confirme os dados que serão enviados.")
	}
	url, ch, mod := "", "", ""
	switch p.Destino {
	case "ollama":
		ms := modelosOllama(enderecoOllama)
		if len(ms) == 0 {
			return nil, ruim("O Ollama não respondeu neste computador ou não tem modelo de conversa instalado.")
		}
		url, mod = enderecoOllama+"/v1/chat/completions", ms[0]
		if p.Modelo != "" {
			if !slices.Contains(ms, p.Modelo) {
				return nil, ruim("O modelo escolhido não está mais instalado no Ollama.")
			}
			mod = p.Modelo
		}
	case "openai":
		url, ch, mod = "https://api.openai.com/v1/chat/completions", os.Getenv("OPENAI_API_KEY"), os.Getenv("QUADRA_OPENAI_MODELO")
		if ch == "" || mod == "" {
			return nil, ruim("Defina as variáveis de ambiente OPENAI_API_KEY e QUADRA_OPENAI_MODELO e abra o Quadra NBA de novo.")
		}
	default:
		return nil, ruim("Destino desconhecido.")
	}
	t, err := conversar(r.Context(), url, ch, mod, p.Texto)
	if err != nil {
		return nil, err
	}
	return map[string]string{"resposta": t, "modelo": mod}, nil
}

var raciocinio = regexp.MustCompile(`(?s)^\s*<think>.*?</think>\s*`)

func conversar(ctx context.Context, url, chave, modelo, texto string) (string, error) {
	b, _ := json.Marshal(map[string]any{"model": modelo, "messages": []map[string]string{{"role": "system", "content": instrucaoIA}, {"role": "user", "content": texto}}})
	req, _ := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	if chave != "" {
		req.Header.Set("Authorization", "Bearer "+chave)
	}
	res, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		return "", erroHTTP{502, "O serviço de IA não respondeu."}
	}
	defer res.Body.Close()
	var x struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&x)
	switch { // a mensagem do serviço não é repetida: pode trazer parte da chave
	case res.StatusCode == 401 || res.StatusCode == 403:
		return "", erroHTTP{502, "O serviço de IA recusou a chave de acesso."}
	case res.StatusCode == 404:
		return "", erroHTTP{502, "O serviço de IA não encontrou o modelo " + modelo + "."}
	case res.StatusCode == 429:
		return "", erroHTTP{502, "O serviço de IA recusou por limite de uso ou falta de crédito."}
	case res.StatusCode != 200 || len(x.Choices) == 0:
		return "", erroHTTP{502, fmt.Sprintf("O serviço de IA falhou (código %d).", res.StatusCode)}
	}
	t := strings.TrimSpace(raciocinio.ReplaceAllString(x.Choices[0].Message.Content, ""))
	if t == "" {
		return "", erroHTTP{502, "O modelo respondeu sem texto. Tente outro modelo."}
	}
	return t, nil
}
