// Package tarefas executa as rotinas de coleta e manutenção. A janela e o
// serviço opcional dividem o mesmo banco; uma reserva com validade impede que
// os dois rodem a mesma tarefa.
package tarefas

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	_ "time/tzdata"

	"quadranba/internal/aovivo"
	"quadranba/internal/base"
	"quadranba/internal/loja"
	"quadranba/internal/motor"
)

type Def struct {
	ID      string `json:"id"`
	Nome    string `json:"nome"`
	Resumo  string `json:"resumo"`
	Minutos int    `json:"minutos"` // intervalo padrão
	Hora    string `json:"hora"`    // horário fixo de Brasília, se houver
}

var Defs = []Def{
	{"base", "Base da temporada", "Calendário, resultados, box scores, lances, arremessos, posses, boletins de lesão e arbitragem da temporada em curso", 180, ""},
	{"aovivo", "Placar ao vivo", "Placar, titulares e box score do dia pela NBA LiveData ou, se ela recusar, placar pela ESPN", 2, ""},
	{"previsoes", "Previsões pré-jogo", "Registra cada jogo nas janelas de 24 h, 12 h, 6 h, 2 h, 1 h, 30 min e 10 min", 5, ""},
	{"validacao", "Validação", "Compara previsões registradas com o placar final e confere a base", 60, ""},
	{"medias", "Médias por posição", "Recalcula a tabela e as referências por posição", 240, ""},
	{"alertas", "Alertas", "Lesões e atuações de favoritos e listas de observação", 30, ""},
	{"relatorio", "Resumo diário", "Grava o boletim do dia em HTML na pasta Relatorios", 0, "09:00"},
	{"backup", "Backup", "Copia e confere o banco de preferências e histórico", 0, "05:00"},
}

type Prog struct {
	Tarefa string `json:"tarefa"`
	Texto  string `json:"texto"`
	Desde  string `json:"desde"`
}

type Agenda struct {
	Loja   *loja.Loja
	Acervo *motor.Acervo
	Vivo   *aovivo.Cliente
	Dono   string
	Bruto  string // pasta de trabalho dos downloads
	Relat  func(t *motor.Temporada, data string) ([]byte, error)
	Prazo  time.Duration
	Agora  func() time.Time
	Adiar  func(id string) bool // opcional: segura a execução automática, por exemplo sem Wi-Fi

	mu     sync.Mutex
	ativas map[string]context.CancelFunc
	prog   map[string]Prog
	dia    *aovivo.Dia
	wg     sync.WaitGroup
}

func Nova(l *loja.Loja, a *motor.Acervo, dono string) *Agenda {
	g := &Agenda{Loja: l, Acervo: a, Vivo: aovivo.Novo(), Dono: dono, Bruto: filepath.Join(l.Pasta, "Coleta"), Prazo: 90 * time.Second, Agora: time.Now,
		ativas: map[string]context.CancelFunc{}, prog: map[string]Prog{}}
	g.Vivo.Liga = &ligacao{g: g}
	for _, d := range Defs {
		l.DB.Exec("INSERT OR IGNORE INTO tarefas(id,ativa,minutos,hora,proxima) VALUES(?,1,?,?,'')", d.ID, d.Minutos, d.Hora)
	}
	// Execuções interrompidas por queda do processo.
	l.DB.Exec(`UPDATE execucoes SET estado='interrompida', fim=?, mensagem='O aplicativo fechou durante a tarefa' WHERE estado='rodando' AND tarefa NOT IN (SELECT tarefa FROM reservas WHERE expira>?)`, loja.Agora(), time.Now().UnixMilli())
	return g
}

var Brasilia, _ = time.LoadLocation("America/Sao_Paulo")
var Leste, _ = time.LoadLocation("America/New_York")

// TemporadaAtual muda em 1º de outubro no horário do Leste dos EUA.
func TemporadaAtual(t time.Time) int {
	t = t.In(Leste)
	if t.Month() >= time.October {
		return t.Year()
	}
	return t.Year() - 1
}

func (g *Agenda) Ligado() bool {
	v := true
	g.Loja.Pref("rotinas.ligadas", &v)
	return v
}

func (g *Agenda) proxima(min int, hora string, de time.Time) string {
	if hora != "" {
		if h, err := time.ParseInLocation("15:04", hora, Brasilia); err == nil {
			b := de.In(Brasilia)
			x := time.Date(b.Year(), b.Month(), b.Day(), h.Hour(), h.Minute(), 0, 0, Brasilia)
			if !x.After(de) {
				x = x.AddDate(0, 0, 1)
			}
			return x.UTC().Format(time.RFC3339)
		}
	}
	return de.Add(time.Duration(max(1, min)) * time.Minute).UTC().Format(time.RFC3339)
}

// Rodar verifica a agenda até o contexto terminar.
func (g *Agenda) Rodar(ctx context.Context) {
	t := time.NewTicker(15 * time.Second)
	defer t.Stop()
	for {
		if g.Ligado() {
			g.Verificar(ctx)
		}
		select {
		case <-ctx.Done():
			g.wg.Wait()
			return
		case <-t.C:
		}
	}
}

func (g *Agenda) Verificar(ctx context.Context) {
	r, err := g.Loja.DB.Query("SELECT id,minutos,hora,proxima FROM tarefas WHERE ativa=1")
	if err != nil {
		return
	}
	type x struct {
		id, hora, prox string
		m              int
	}
	var xs []x
	for r.Next() {
		var y x
		r.Scan(&y.id, &y.m, &y.hora, &y.prox)
		xs = append(xs, y)
	}
	r.Close()
	ag := g.Agora()
	for _, y := range xs {
		if y.prox == "" && y.hora != "" {
			g.Loja.DB.Exec("UPDATE tarefas SET proxima=? WHERE id=?", g.proxima(y.m, y.hora, ag), y.id)
			continue
		}
		if p, err := time.Parse(time.RFC3339, y.prox); err == nil && p.After(ag) {
			continue
		}
		if g.Adiar != nil && g.Adiar(y.id) {
			continue
		}
		g.Iniciar(ctx, y.id)
	}
}

// Iniciar roda uma tarefa agora, se ninguém mais estiver com ela.
func (g *Agenda) Iniciar(ctx context.Context, id string) bool {
	var def *Def
	for i := range Defs {
		if Defs[i].ID == id {
			def = &Defs[i]
		}
	}
	if def == nil {
		return false
	}
	g.mu.Lock()
	if g.ativas[id] != nil {
		g.mu.Unlock()
		return false
	}
	if !g.Loja.Reservar(id, g.Dono, g.Prazo) {
		g.mu.Unlock()
		return false
	}
	c, cancel := context.WithCancel(ctx)
	g.ativas[id] = cancel
	g.prog[id] = Prog{id, "Iniciando", loja.Agora()}
	g.mu.Unlock()
	res, err := g.Loja.DB.Exec("INSERT INTO execucoes(tarefa,inicio,estado,dono) VALUES(?,?,'rodando',?)", id, loja.Agora(), g.Dono)
	var ex int64
	if err == nil {
		ex, _ = res.LastInsertId()
	}
	g.wg.Add(1)
	go func() {
		defer g.wg.Done()
		fim := make(chan struct{})
		go func() { // renova a reserva; se a perder, cancela
			t := time.NewTicker(g.Prazo / 3)
			defer t.Stop()
			for {
				select {
				case <-fim:
					return
				case <-t.C:
					if !g.Loja.Reservar(id, g.Dono, g.Prazo) {
						cancel()
						return
					}
				}
			}
		}()
		n, msg, err := g.executar(c, id)
		close(fim)
		est := "concluída"
		if err != nil {
			est, msg = "falhou", err.Error()
			if errors.Is(err, context.Canceled) {
				est, msg = "cancelada", "Cancelada"
			}
		}
		cancel()
		g.Loja.DB.Exec("UPDATE execucoes SET fim=?,estado=?,registros=?,mensagem=? WHERE id=?", loja.Agora(), est, n, msg, ex)
		var m int
		var h string
		g.Loja.DB.QueryRow("SELECT minutos,hora FROM tarefas WHERE id=?", id).Scan(&m, &h)
		prox := g.proxima(m, h, g.Agora())
		if est == "falhou" { // recuperação limitada: espera cresce com as falhas seguidas
			k := g.falhas(id)
			if k <= 4 {
				prox = g.Agora().Add(time.Duration(5*(1<<k)) * time.Minute).UTC().Format(time.RFC3339)
			}
		}
		g.Loja.DB.Exec("UPDATE tarefas SET proxima=? WHERE id=?", prox, id)
		g.Loja.DB.Exec("DELETE FROM execucoes WHERE tarefa=? AND id NOT IN (SELECT id FROM execucoes WHERE tarefa=? ORDER BY id DESC LIMIT 200)", id, id)
		g.Loja.Liberar(id, g.Dono)
		g.mu.Lock()
		delete(g.ativas, id)
		delete(g.prog, id)
		g.mu.Unlock()
	}()
	return true
}

func (g *Agenda) falhas(id string) int {
	r, err := g.Loja.DB.Query("SELECT estado FROM execucoes WHERE tarefa=? ORDER BY id DESC LIMIT 10", id)
	if err != nil {
		return 0
	}
	defer r.Close()
	n := 0
	for r.Next() {
		var s string
		r.Scan(&s)
		if s != "falhou" {
			break
		}
		n++
	}
	return n
}

func (g *Agenda) Cancelar(id string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if c := g.ativas[id]; c != nil {
		c()
	}
}

func (g *Agenda) Esperar() { g.wg.Wait() }

// Temporada é o nome da coleta pedida pela pessoa para uma temporada qualquer.
const Temporada = "temporada"

// BaixarTemporada atende ao pedido de uma temporada, com avanço e registro no
// histórico como as rotinas.
func (g *Agenda) BaixarTemporada(ctx context.Context, ano int) (int, string, error) {
	var ex int64
	if r, err := g.Loja.DB.Exec("INSERT INTO execucoes(tarefa,inicio,estado,dono) VALUES(?,?,'rodando',?)", Temporada, loja.Agora(), g.Dono); err == nil {
		ex, _ = r.LastInsertId()
	}
	n, msg, err := g.AtualizarBase(ctx, ano, Temporada)
	est, reg := "concluída", msg
	if errors.Is(err, context.Canceled) {
		est, reg = "cancelada", base.NomeTemporada(ano)+": cancelada"
	} else if err != nil {
		est, reg = "falhou", base.NomeTemporada(ano)+": "+err.Error()
	}
	g.Loja.DB.Exec("UPDATE execucoes SET fim=?,estado=?,registros=?,mensagem=? WHERE id=?", loja.Agora(), est, n, reg, ex)
	g.mu.Lock()
	delete(g.prog, Temporada)
	g.mu.Unlock()
	return n, msg, err
}

func (g *Agenda) dizer(id, s string) {
	g.mu.Lock()
	p := g.prog[id]
	p.Tarefa, p.Texto = id, s
	g.prog[id] = p
	g.mu.Unlock()
}

func (g *Agenda) Progresso() []Prog {
	g.mu.Lock()
	defer g.mu.Unlock()
	out := []Prog{}
	for _, p := range g.prog {
		out = append(out, p)
	}
	return out
}

func (g *Agenda) Dia() *aovivo.Dia {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.dia == nil {
		if d, err := g.Loja.Doc("cache", "aovivo"); err == nil {
			x := &aovivo.Dia{}
			if json.Unmarshal(d.Dados, x) == nil {
				g.dia = x
			}
		}
	}
	return g.dia
}

// Placar é um resultado lido ao vivo, usado até a fonte das estatísticas trazer o jogo.
type Placar struct {
	aovivo.JogoVivo
	Data string `json:"data"`
}

// GuardarDia registra a leitura e mantém os placares finais dos últimos dias.
func (g *Agenda) GuardarDia(d *aovivo.Dia) {
	ps := []Placar{}
	for _, p := range g.Placares() {
		if p.Data != d.Data && p.Data >= motor.Somar(d.Data, -5) {
			ps = append(ps, p)
		}
	}
	for _, j := range d.Jogos {
		if j.Status == 3 {
			ps = append(ps, Placar{j, d.Data})
		}
	}
	g.mu.Lock()
	g.dia = d
	g.mu.Unlock()
	b, _ := json.Marshal(d)
	g.Loja.SalvarDoc("cache", "aovivo", b)
	b, _ = json.Marshal(ps)
	g.Loja.SalvarDoc("cache", "placares", b)
}

func (g *Agenda) Placares() []Placar {
	ps := []Placar{}
	if d, err := g.Loja.Doc("cache", "placares"); err == nil {
		json.Unmarshal(d.Dados, &ps)
	}
	ev := map[string]string{}
	for _, p := range ps {
		if p.Evento != "" {
			ev[p.ID] = p.Evento
		}
	}
	g.Vivo.Lembrar(ev)
	return ps
}

func (g *Agenda) executar(ctx context.Context, id string) (n int, msg string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("erro interno: %v", r)
		}
	}()
	switch id {
	case "base":
		return g.AtualizarBase(ctx, TemporadaAtual(g.Agora()), "base")
	case "aovivo":
		d, err := g.Vivo.Placar(ctx)
		if err != nil {
			return 0, "", err
		}
		g.GuardarDia(d)
		m := "Jogos de " + motor.DataBR(d.Data) + ", lidos na " + d.Fonte
		if d.Aviso != "" {
			m += ", porque " + d.Aviso
		}
		return len(d.Jogos), m, nil
	case "previsoes":
		return g.capturar(ctx)
	case "validacao":
		return g.validar(ctx)
	case "medias":
		t, err := g.temporada()
		if err != nil {
			return 0, "", err
		}
		x := t.Tabela(motor.Recorte{Fase: base.Regular, Periodo: "tudo", Base: "time"}, "jogo")
		return len(x), "Tabela recalculada", nil
	case "alertas":
		return g.alertar()
	case "relatorio":
		t, err := g.temporada()
		if err != nil {
			return 0, "", err
		}
		if g.Relat == nil {
			return 0, "Nada a gravar", nil
		}
		d := t.DadosAte(motor.Recorte{Fase: "TODAS"})
		b, err := g.Relat(t, d)
		if err != nil {
			return 0, "", err
		}
		p := filepath.Join(g.Loja.Pasta, "Relatorios")
		os.MkdirAll(p, 0o755)
		nome := "boletim-" + d + ".html"
		return 1, "Gravado em Relatorios/" + nome, os.WriteFile(filepath.Join(p, nome), b, 0o644)
	case "backup":
		s, err := g.Loja.Backup("diario")
		return 1, s, err
	}
	return 0, "", errors.New("tarefa desconhecida")
}

func (g *Agenda) temporada() (*motor.Temporada, error) {
	at := TemporadaAtual(g.Agora())
	if t, err := g.Acervo.Abrir(at); err == nil {
		return t, nil
	}
	v := g.Acervo.Instaladas()
	if len(v) == 0 {
		return nil, errors.New("nenhuma temporada instalada")
	}
	return g.Acervo.Abrir(v[0])
}

// AtualizarBase baixa a temporada para uma pasta de trabalho e só troca a base
// depois de converter e conferir. Um download interrompido é retomado se tiver
// menos de duas horas.
func (g *Agenda) AtualizarBase(ctx context.Context, ano int, tarefa string) (int, string, error) {
	p := filepath.Join(g.Bruto, strconv.Itoa(ano))
	if i, err := os.Stat(p); err == nil && time.Since(i.ModTime()) > 2*time.Hour {
		os.RemoveAll(p)
	}
	if err := base.Baixar(ctx, p, ano, false, func(s string) { g.dizer(tarefa, s) }); err != nil {
		return 0, "", err
	}
	if err := ctx.Err(); err != nil {
		return 0, "", err
	}
	defer g.Acervo.Folga(700 << 20)()
	dst := filepath.Join(g.Acervo.Pasta, strconv.Itoa(ano))
	m, err := base.Converter(p, dst, ano, func(s string) { g.dizer(tarefa, s) })
	if err != nil {
		os.RemoveAll(p)
		return 0, "", err
	}
	g.dizer(tarefa, "Atualizando resumos")
	if err := motor.GravarResumo(g.Acervo.Pasta, ano); err != nil {
		return 0, "", err
	}
	g.Acervo.Esquecer(ano)
	os.RemoveAll(p)
	g.Loja.DefinirPref("coleta.ultima", map[string]any{"em": loja.Agora(), "dadosAte": m.DadosAte, "temporada": ano})
	msg := base.NomeTemporada(ano) + " até " + motor.DataBR(m.DadosAte)
	if s := faltou(ano, m.Ausentes); s != "" {
		msg += "; sem " + s
	}
	return m.Linhas["atuacoes"], msg, nil
}

// faltou descreve o que a fonte deveria ter mandado e não mandou.
func faltou(ano int, tabelas []string) string {
	nomes := map[string]string{"lesoes": "boletins de lesão", "arbitros": "arbitragem", "tecnicos": "técnicos", "classificacao": "classificação", "confrontos": "marcação individual",
		"jogadas": "tipos de jogada", "rastreio": "rastreamento", "esforco": "esforço", "transacoes": "notas de movimentação", "horarios": "horários", "ligacao": "ligação com a ESPN"}
	desde := map[string]int{"transacoes": 2025}
	for _, t := range base.Tabelas {
		if c, _, _ := strings.Cut(t.Chave, "/"); desde[c] == 0 || t.Desde < desde[c] {
			desde[c] = t.Desde
		}
	}
	var v []string
	for _, c := range tabelas {
		if ano < desde[c] {
			continue
		}
		if n := nomes[c]; n != "" {
			c = n
		}
		v = append(v, c)
	}
	return strings.Join(v, ", ")
}

type janela struct {
	nome string
	min  int
}

var Janelas = []janela{{"24h", 1440}, {"12h", 720}, {"6h", 360}, {"2h", 120}, {"1h", 60}, {"30min", 30}, {"10min", 10}}

// JanelaDe devolve a menor janela já aberta. Quem abre o aplicativo tarde
// registra só a janela corrente, com a antecedência real.
func JanelaDe(faltam int) string {
	r := ""
	for _, j := range Janelas {
		if faltam <= j.min && faltam > 0 {
			r = j.nome
		}
	}
	return r
}

func (g *Agenda) capturar(ctx context.Context) (int, string, error) {
	t, err := g.temporada()
	if err != nil {
		return 0, "", err
	}
	ag := g.Agora()
	n := 0
	for i := range t.Jogos {
		j := &t.Jogos[i]
		ini, err := time.Parse("2006-01-02T15:04Z07:00", j.Inicio)
		if err != nil || j.Final || !ini.After(ag) || ini.Sub(ag) > 24*time.Hour {
			continue
		}
		if ctx.Err() != nil {
			return n, "", ctx.Err()
		}
		falta := int(ini.Sub(ag).Minutes())
		jan := JanelaDe(max(falta, 1))
		var tem int
		g.Loja.DB.QueryRow("SELECT count(*) FROM capturas WHERE jogo=? AND janela=? AND aovivo=0", j.ID, jan).Scan(&tem)
		if tem > 0 {
			continue
		}
		p, err := g.Acervo.Prever(t, j.ID, nil)
		if err != nil {
			return n, "", err
		}
		if err := RegistrarCaptura(g.Loja, p, jan, ag, ini, false); err != nil {
			return n, "", err
		}
		n++
	}
	return n, fmt.Sprintf("%d previsões registradas", n), nil
}

func num(v any) float64 { f, _ := v.(float64); return f }

func RegistrarCaptura(l *loja.Loja, p *motor.Previsao, jan string, ag, ini time.Time, vivo bool) error {
	if !vivo && !ini.After(ag) {
		return errors.New("o jogo já começou: a captura pré-jogo não foi registrada")
	}
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	_, err = l.DB.Exec("INSERT OR IGNORE INTO capturas(jogo,janela,criada,inicio,antecedencia,modelo,corte,aovivo,chance,pc,pf,dados) VALUES(?,?,?,?,?,?,?,?,?,?,?,?)",
		p.Jogo.ID, jan, ag.UTC().Format(time.RFC3339), ini.UTC().Format(time.RFC3339), int(ini.Sub(ag).Minutes()), p.Modelo, p.Corte, vivo, num(p.Chance), num(p.PtsCasa), num(p.PtsFora), string(b))
	return err
}

func (g *Agenda) validar(ctx context.Context) (int, string, error) {
	t, err := g.temporada()
	if err != nil {
		return 0, "", err
	}
	r, err := g.Loja.DB.Query("SELECT DISTINCT jogo FROM capturas WHERE jogo NOT IN (SELECT jogo FROM resultados)")
	if err != nil {
		return 0, "", err
	}
	var ids []string
	for r.Next() {
		var s string
		r.Scan(&s)
		ids = append(ids, s)
	}
	r.Close()
	n := 0
	for _, id := range ids {
		if j := t.JogoIdx[id]; j != nil && j.Final {
			g.Loja.DB.Exec("INSERT OR IGNORE INTO resultados VALUES(?,?,?,?)", id, j.PC, j.PF, loja.Agora())
			n++
		}
	}
	msg := fmt.Sprintf("%d jogos conferidos", n)
	if len(t.Manifesto.Avisos) > 0 {
		msg += "; base: " + strings.Join(t.Manifesto.Avisos, "; ")
	}
	return n, msg, ctx.Err()
}

func (g *Agenda) alertar() (int, string, error) {
	t, err := g.temporada()
	if err != nil {
		return 0, "", err
	}
	seg := map[int64]bool{}
	var fav []struct {
		Tipo string `json:"tipo"`
		ID   int64  `json:"id"`
	}
	g.Loja.Pref("favoritos", &fav)
	for _, f := range fav {
		if f.Tipo == "jogador" {
			seg[f.ID] = true
		}
	}
	ls, _ := g.Loja.Docs("listas")
	for _, d := range ls {
		var x struct {
			Itens []struct {
				PID int64 `json:"pid"`
			} `json:"itens"`
		}
		json.Unmarshal(d.Dados, &x)
		for _, i := range x.Itens {
			seg[i.PID] = true
		}
	}
	n := 0
	hoje := g.Agora().In(Leste).Format("2006-01-02")
	tr := map[string]string{"Out": "fora", "Doubtful": "improvável", "Questionable": "em dúvida", "Probable": "provável", "Available": "liberado"}
	for _, l := range t.Les {
		if seg[l.PID] && l.Data >= motor.Somar(hoje, -1) {
			if g.Loja.Alertar(fmt.Sprintf("les|%d|%s|%s", l.PID, l.Data, l.Status), fmt.Sprintf("%s: %s em %s", l.Nome, tr[l.Status], motor.DataBR(l.Data)), fmt.Sprintf("jogador/%d", l.PID)) {
				n++
			}
		}
	}
	d := t.DadosAte(motor.Recorte{Fase: "TODAS"})
	for _, x := range t.BoletimDia(d, 0).Destaques {
		p := x["pid"].(int64)
		if seg[p] {
			a := x["a"].(*base.Atuacao)
			if g.Loja.Alertar(fmt.Sprintf("jogo|%d|%s", p, a.Jogo), fmt.Sprintf("%s: %d pontos, %d rebotes e %d assistências em %s", a.Nome, a.PTS, a.ORB+a.DRB, a.AST, motor.DataBR(d)), "jogo/"+a.Jogo) {
				n++
			}
		}
	}
	return n, fmt.Sprintf("%d alertas novos", n), nil
}
