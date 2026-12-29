// Package api serve a interface e a API local. Só atende em 127.0.0.1, sob um
// prefixo aleatório por sessão, e confere a origem de toda escrita.
package api

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"path/filepath"
	"runtime/debug"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"quadranba/internal/base"
	"quadranba/internal/loja"
	"quadranba/internal/motor"
	"quadranba/internal/tarefas"
)

type App struct {
	Versao    string
	Sistema   string // vazio: computador; "android" ou "ios": celular
	Acervo    *motor.Acervo
	Loja      *loja.Loja
	Agenda    *tarefas.Agenda
	UI        fs.FS
	Runtime   string // pasta Runtime ao lado do executável
	Servico   Servico
	Fechar    func()
	Tela      func(bool)
	Tema      func(escuro bool) // barra de título
	Reiniciar func()
	Baixados  func() (string, error) // pasta Downloads; nula fora da janela
	Mostrar   func(caminho string) error

	salvosMu sync.Mutex
	salvos   []string

	token string
	host  string
	mux   *http.ServeMux
	ctx   context.Context
	integ integracao

	portaMu sync.Mutex
	porta   net.Listener // nula enquanto pausado
	srv     *http.Server

	avMu    sync.Mutex
	av      *motor.Avaliacao
	avChave string
}

// Servico liga e desliga o modo em segundo plano no Windows.
type Servico interface {
	Ligado() bool
	Definir(bool) error
	Estado() EstadoServico
}

// EstadoServico diz por qual cópia do programa o serviço inicia.
type EstadoServico struct {
	Caminho  string `json:"caminho"`  // vazio: não está registrado no Windows
	Aqui     bool   `json:"aqui"`     // é esta mesma cópia
	Existe   bool   `json:"existe"`   // o arquivo ainda está lá
	Trocando bool   `json:"trocando"` // a cópia antiga está terminando
}

type erroHTTP struct {
	cod int
	msg string
}

func (e erroHTTP) Error() string { return e.msg }

func ruim(f string, a ...any) error { return erroHTTP{400, fmt.Sprintf(f, a...)} }
func nada(f string, a ...any) error { return erroHTTP{404, fmt.Sprintf(f, a...)} }

func aleatorio() string {
	b := make([]byte, 20)
	rand.Read(b)
	return hex.EncodeToString(b)
}

// Ouvir abre uma porta dinâmica e devolve o endereço da interface.
func (a *App) Ouvir(ctx context.Context, porta int) (string, *http.Server, error) {
	l, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", porta))
	if err != nil {
		return "", nil, err
	}
	a.ctx = ctx
	a.host = l.Addr().String()
	if a.token == "" {
		a.token = aleatorio()
	}
	a.rotas()
	s := &http.Server{Handler: a, ReadHeaderTimeout: 10 * time.Second, BaseContext: func(net.Listener) context.Context { return ctx }}
	a.srv, a.porta = s, l
	go s.Serve(l)
	a.integ.app = a
	a.integ.aplicar()
	return "http://" + a.host + "/" + a.token + "/", s, nil
}

// Pausar solta a porta quando o aplicativo sai da tela: o iPhone toma as portas
// de quem fica parado. Retomar abre a mesma, e a página continua de onde estava.
func (a *App) Pausar() {
	a.portaMu.Lock()
	defer a.portaMu.Unlock()
	if a.porta != nil {
		a.porta.Close()
		a.porta = nil
	}
}

func (a *App) Retomar() error {
	a.portaMu.Lock()
	defer a.portaMu.Unlock()
	if a.porta != nil {
		return nil
	}
	l, err := net.Listen("tcp4", a.host)
	if err != nil {
		return err
	}
	a.porta = l
	go a.srv.Serve(l)
	return nil
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
	if r.Host != a.host { // impede DNS rebinding
		http.Error(w, "endereço recusado", 403)
		return
	}
	p := strings.TrimPrefix(r.URL.Path, "/")
	t, resto, _ := strings.Cut(p, "/")
	if subtle.ConstantTimeCompare([]byte(t), []byte(a.token)) != 1 {
		http.Error(w, "não encontrado", 404)
		return
	}
	if r.Method != "GET" && r.Method != "HEAD" {
		if o := r.Header.Get("Origin"); o != "http://"+a.host || r.Header.Get("X-Quadra") != "1" {
			http.Error(w, "origem recusada", 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 64<<20)
	}
	r.URL.Path = "/" + resto
	if strings.HasPrefix(resto, "api/") {
		a.mux.ServeHTTP(w, r)
		return
	}
	csp := "default-src 'self'; img-src 'self' data: blob: https://cdn.nba.com https://a.espncdn.com; media-src blob:; style-src 'self' 'unsafe-inline'; script-src 'self' 'wasm-unsafe-eval'; worker-src 'self' blob:; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'"
	if strings.HasPrefix(resto, "pyodide/") || resto == "py.worker.js" { // o Python roda sem rede e só dentro do worker
		csp = "default-src 'none'; script-src 'self' 'unsafe-eval' 'wasm-unsafe-eval'; connect-src 'self'"
		h.Set("Cache-Control", "max-age=3600")
	}
	h.Set("Content-Security-Policy", csp)
	if strings.HasSuffix(resto, ".wasm") {
		h.Set("Content-Type", "application/wasm")
	}
	http.FileServerFS(a.UI).ServeHTTP(w, r)
}

type rota = func(r *http.Request) (any, error)

func (a *App) j(padrao string, f rota) {
	a.mux.HandleFunc(padrao, func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if x := recover(); x != nil {
				log.Printf("falha em %s: %v\n%s", r.URL.Path, x, debug.Stack())
				responder(w, 500, map[string]string{"erro": "Erro interno ao calcular esta tela."})
			}
		}()
		v, err := f(r)
		if err != nil {
			cod := 500
			var e erroHTTP
			if errors.As(err, &e) {
				cod = e.cod
			}
			if cod >= 500 {
				log.Println("falha em", r.URL.Path+":", err)
			}
			responder(w, cod, map[string]string{"erro": err.Error()})
			return
		}
		if b, ok := v.(arquivo); ok {
			w.Header().Set("Content-Type", b.tipo)
			w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, b.nome))
			w.Write(b.dados)
			return
		}
		responder(w, 200, v)
	})
}

type arquivo struct {
	nome, tipo string
	dados      []byte
}

func responder(w http.ResponseWriter, cod int, v any) {
	b, err := json.Marshal(v)
	if err != nil {
		cod, b = 500, []byte(`{"erro":"resposta inválida"}`)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(cod)
	w.Write(b)
}

func corpo(r *http.Request, v any) error {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		return ruim("Pedido inválido.")
	}
	return nil
}

func inteiro(r *http.Request, k string, p int) int {
	if n, err := strconv.Atoi(r.URL.Query().Get(k)); err == nil {
		return n
	}
	return p
}
func longo(r *http.Request, k string) int64 {
	n, _ := strconv.ParseInt(r.URL.Query().Get(k), 10, 64)
	return n
}
func idDe(r *http.Request) int64 {
	n, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return n
}

func data(s string) string {
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return ""
	}
	return s
}

func recorte(r *http.Request) motor.Recorte {
	q := r.URL.Query()
	x := motor.Recorte{Fase: q.Get("fase"), Periodo: q.Get("periodo"), Base: q.Get("base"), De: data(q.Get("de")), Ate: data(q.Get("ate")), Corte: data(q.Get("corte"))}
	if x.Fase == "" {
		x.Fase = base.Regular
	}
	if x.Periodo == "" {
		x.Periodo = "tudo"
	}
	return x
}

func (a *App) temp(r *http.Request) (*motor.Temporada, motor.Recorte, error) {
	v := a.Acervo.Instaladas()
	if len(v) == 0 {
		return nil, motor.Recorte{}, nada("Nenhuma temporada está instalada. Abra Tarefas e dados para baixar uma.")
	}
	t, err := a.Acervo.Abrir(inteiro(r, "ano", v[0]))
	if err != nil {
		return nil, motor.Recorte{}, nada("%s", err.Error())
	}
	return t, recorte(r), nil
}

// t cria uma rota que depende da temporada e do recorte.
func (a *App) t(padrao string, f func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error)) {
	a.j(padrao, func(r *http.Request) (any, error) {
		t, x, err := a.temp(r)
		if err != nil {
			return nil, err
		}
		return f(r, t, x)
	})
}

func (a *App) rotas() {
	a.mux = http.NewServeMux()
	a.j("GET /api/estado", a.estado)
	a.j("POST /api/arquivos", a.salvarArquivo)
	a.j("POST /api/arquivos/mostrar", a.mostrarArquivo)
	a.t("GET /api/temporada", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		return map[string]any{"ano": t.Ano, "nome": base.NomeTemporada(t.Ano), "manifesto": t.Manifesto, "equipes": t.Eq, "allStar": t.AllStar, "dadosAte": t.DadosAte(motor.Recorte{Fase: "TODAS"}), "descricao": x.Descrever(t)}, nil
	})
	a.t("GET /api/painel", a.painel)
	a.j("GET /api/busca", a.busca)
	a.t("GET /api/tabela", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		return map[string]any{"linhas": t.Tabela(x, r.URL.Query().Get("modo")), "descricao": x.Descrever(t), "tsLiga": motor.Num(t.TSLiga(x))}, nil
	})
	a.t("GET /api/jogador/{id}", a.jogador)
	a.t("GET /api/jogador/{id}/arremessos", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		q := r.URL.Query()
		f := motor.FiltroArr{Pos: q.Get("pos"), Per: inteiro(r, "per", 0), Tipo: q.Get("tipo"), Placar: q.Get("placar"), DistMin: inteiro(r, "dmin", 0), DistMax: inteiro(r, "dmax", 0), Zona: q.Get("zona")}
		if s := strings.Split(q.Get("ret"), ","); len(s) == 4 {
			for _, y := range s {
				v, err := strconv.ParseFloat(y, 64)
				if err != nil {
					return nil, ruim("Seleção inválida.")
				}
				f.Ret = append(f.Ret, v)
			}
		}
		return t.MapaJogador(idDe(r), x, f)
	})
	a.t("GET /api/jogador/{id}/trajetoria", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		if x.Corte != "" && x.Corte < t.DadosAte(motor.Recorte{Fase: base.Regular}) {
			return nil, ruim("A trajetória usa temporadas inteiras. Remova a data de corte ou escolha uma temporada anterior.")
		}
		return a.Acervo.Trajetoria(idDe(r), t.Ano, 500), nil
	})
	a.t("GET /api/jogador/{id}/perfis", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		e, p := t.PerfisDe(idDe(r), x, float64(inteiro(r, "min", minimo(t, x))))
		c, n := t.Consistencia(idDe(r), x)
		return map[string]any{"perfis": e, "percentis": p, "consistencia": motor.Num(c), "nConsistencia": n}, nil
	})
	a.t("GET /api/arquetipos", a.arquetipos)
	a.t("GET /api/equipes", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) { return t.Equipes(x), nil })
	a.t("GET /api/equipe/{id}", a.equipe)
	a.t("GET /api/classificacao", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		return map[string]any{"linhas": t.Classificacao(x.Corte), "ate": t.DadosAte(motor.Recorte{Fase: base.Regular, Corte: x.Corte}), "limiteTrocas": limiteTrocas[t.Ano]}, nil
	})
	a.t("GET /api/jogos", a.jogos)
	a.t("GET /api/jogo/{id}", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		j := t.JogoIdx[r.PathValue("id")]
		if j == nil {
			return nil, nada("Jogo não encontrado nesta temporada.")
		}
		if x.Corte != "" && j.Data > x.Corte {
			return nil, ruim("Este jogo é posterior à data de corte.")
		}
		pre := 2.2 // só o mando, quando não há previsão
		if c, ok := a.Acervo.Chances(t, []*base.Jogo{j}, "")[j.ID]; ok {
			pc, _ := c.PtsCasa.(float64)
			pf, _ := c.PtsFora.(float64)
			pre = pc - pf
		}
		return t.Central(j.ID, pre)
	})
	a.t("GET /api/formacoes", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		return t.Formacoes(longo(r, "time"), inteiro(r, "tam", 5), x, inteiro(r, "min", 50), longo(r, "com"), r.URL.Query().Get("fecha") == "1")
	})
	a.t("GET /api/quatro", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		v, n, err := t.QuatroCasos(longo(r, "time"), longo(r, "a"), longo(r, "b"), x)
		return map[string]any{"casos": v, "jogos": n}, err
	})
	a.t("GET /api/confrontos", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		if x.Corte != "" || x.Fase != base.Regular || x.Periodo != "tudo" {
			return map[string]any{"linhas": []any{}, "aviso": "Os confrontos defensivos são um total da temporada regular inteira. Remova corte, fase e período para vê-los."}, nil
		}
		atk, def := longo(r, "atk"), longo(r, "def")
		out := []map[string]any{}
		for _, c := range t.Confrontos() {
			if (atk == 0 || c.Atk == atk) && (def == 0 || c.Def == def) && atk+def != 0 {
				out = append(out, map[string]any{"c": c, "atk": t.NomeDe(c.Atk), "def": t.NomeDe(c.Def)})
			}
		}
		sort.Slice(out, func(i, j int) bool {
			a, b := out[i]["c"].(base.Confronto), out[j]["c"].(base.Confronto)
			if a.Posses != b.Posses {
				return a.Posses > b.Posses
			}
			return a.Atk < b.Atk || a.Atk == b.Atk && a.Def < b.Def
		})
		return map[string]any{"linhas": out[:min(60, len(out))], "aviso": map[bool]string{true: "A fonte publica confrontos a partir de 2017–18."}[len(t.Confrontos()) == 0]}, nil
	})
	a.t("GET /api/avancado", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		pid, av := longo(r, "pid"), t.Avancado()
		sai := map[string]any{}
		const inteira = "Este é um total da fase inteira. Escolha temporada regular ou playoffs, sem corte nem período, para vê-lo."
		switch r.URL.Query().Get("tabela") {
		case "jogadas":
			v := []base.Jogada{}
			for _, l := range av.Jogadas {
				if l.Fase == x.Fase && (pid == 0 || l.PID == pid) {
					v = append(v, l)
				}
			}
			if len(av.Jogadas) == 0 {
				sai["aviso"] = "A fonte publica tipos de jogada a partir de 2015–16."
			} else if !x.FaseInteira() {
				v, sai["aviso"] = v[:0], inteira
			}
			sai["linhas"] = v
		case "rastreio":
			v := []base.Rastreio{}
			for _, l := range av.Rastreio {
				if l.Fase == x.Fase && (pid == 0 || l.PID == pid) {
					v = append(v, l)
				}
			}
			if len(av.Rastreio) == 0 {
				sai["aviso"] = "A fonte publica rastreamento a partir de 2013–14."
			} else if !x.FaseInteira() {
				v, sai["aviso"] = v[:0], inteira
			}
			sai["linhas"] = v
		case "esforco":
			v := t.EsforcoDe(x)
			if pid != 0 {
				v = slices.DeleteFunc(v, func(l motor.LinhaEsforco) bool { return l.PID != pid })
			}
			if !av.TemEsf {
				sai["aviso"] = "A fonte publica indicadores de esforço a partir dos playoffs de 2015–16."
			}
			sai["linhas"] = v
		case "transacoes":
			v := t.TransacoesAte(x.Corte, longo(r, "time"), pid)
			if len(av.Trans) == 0 {
				sai["aviso"] = "A fonte publica movimentações a partir de janeiro de 2026."
			}
			sai["linhas"] = v[:min(len(v), 600)]
		default:
			return nil, ruim("Tabela desconhecida.")
		}
		return sai, nil
	})
	a.t("GET /api/prever/{id}", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		f := map[int64]int{}
		for i, k := range []string{"fora", "joga"} {
			for _, s := range strings.Split(r.URL.Query().Get(k), ",") {
				if n, err := strconv.ParseInt(s, 10, 64); err == nil {
					f[n] = i
				}
			}
		}
		p, err := a.Acervo.PreverCom(t, r.PathValue("id"), f, x.Corte)
		if err != nil {
			return nil, nada("%s", err.Error())
		}
		return p, nil
	})
	a.t("GET /api/ausencia", a.ausencia)
	a.t("GET /api/lesoes", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		ref := x.Corte
		if ref == "" {
			ref = a.hoje(t)
		}
		return map[string]any{"ref": ref, "linhas": t.Situacoes(ref), "chances": t.ChanceProximo(ref, x.Corte), "cobertura": len(t.Les) > 0}, nil
	})
	a.t("GET /api/simular", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		return a.Acervo.SimularTemporada(t, x.Corte, max(500, min(20000, inteiro(r, "n", 5000))), uint64(inteiro(r, "semente", 1))), nil
	})
	a.t("GET /api/previsoes", a.previsoes)
	a.j("GET /api/avaliar", a.avaliar)
	a.j("GET /api/capturas", a.capturas)
	a.j("POST /api/registro", a.registrar)
	a.j("GET /api/diagnostico", a.diagnostico)
	a.j("GET /api/licencas", a.licencas)
	a.t("GET /api/tecnicos", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) { return t.Tecnicos(x), nil })
	a.t("GET /api/arbitros", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		l, c := t.Arbitros(x)
		return map[string]any{"linhas": l, "cobertura": c}, nil
	})
	a.t("GET /api/premios", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		return a.Acervo.Premios(t, x), nil
	})
	a.j("GET /api/campeoes", func(r *http.Request) (any, error) {
		return map[string]any{"campeoes": a.Acervo.Campeoes(data(r.URL.Query().Get("corte"))), "premios": PremiosOficiais, "fonte": FontePremios}, nil
	})
	a.t("GET /api/eras", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		if m := r.URL.Query().Get("met"); !slices.Contains(motor.MetricasEras, m) {
			return nil, ruim("Indicador desconhecido: %s.", m)
		}
		return a.Acervo.Eras(r.URL.Query().Get("met"), float64(inteiro(r, "min", 1000)), t.Ano), nil
	})
	a.t("GET /api/recordes", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		q := r.URL.Query()
		return a.Acervo.Recordes(q.Get("met"), q.Get("modo"), q.Get("escopo"), x.Fase, float64(inteiro(r, "min", 1000)), t.Ano), nil
	})
	a.j("GET /api/draft", a.draft)
	a.t("GET /api/retrospecto", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		ea, eb := longo(r, "a"), longo(r, "b")
		if ea == 0 || eb == 0 || ea == eb {
			return nil, ruim("Escolha duas equipes diferentes.")
		}
		return a.Acervo.Retrospecto(ea, eb, t.Ano, x.Corte), nil
	})
	a.t("GET /api/plano", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		return t.Plano(longo(r, "atk"), longo(r, "def"), x)
	})
	a.t("POST /api/rotacao", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		var p motor.PedidoRot
		if err := corpo(r, &p); err != nil {
			return nil, err
		}
		v, err := t.MontarRotacao(p, x)
		if err != nil {
			return nil, ruim("%s", err.Error())
		}
		return v, nil
	})
	a.t("GET /api/boletim", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		d := data(r.URL.Query().Get("data"))
		if d == "" {
			d = t.DadosAte(motor.Recorte{Fase: "TODAS", Corte: x.Corte})
		}
		if x.Corte != "" && d > x.Corte {
			return nil, ruim("Esta data é posterior ao corte.")
		}
		return t.BoletimDia(d, longo(r, "time")), nil
	})
	a.rotasUsuario()
	a.rotasFranquia()
	a.rotasDados()
}

func minimo(t *motor.Temporada, x motor.Recorte) int {
	if x.Ultimos() > 0 || x.Fase != base.Regular {
		return 60
	}
	m := 0
	for _, l := range t.Classificacao(x.Corte) {
		m = max(m, l.V+l.D)
	}
	return max(60, m*12)
}

func (a *App) hoje(t *motor.Temporada) string {
	h := time.Now().In(tarefas.Leste).Format("2006-01-02")
	d := t.DadosAte(motor.Recorte{Fase: "TODAS"})
	if t.Ano != tarefas.TemporadaAtual(time.Now()) {
		return d
	}
	return h
}

// previsoes devolve a chance dos jogos ainda não disputados, da data de
// referência em diante, para os cartões de jogo.
func (a *App) previsoes(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
	ref := x.Corte
	if ref == "" {
		ref = a.hoje(t)
	} else {
		ref = motor.Somar(ref, 1) // jogos do próprio dia do corte já aparecem com resultado
	}
	var js []*base.Jogo
	for i := range t.Jogos {
		if j := &t.Jogos[i]; j.Data >= ref && (x.Corte != "" || !j.Final) {
			js = append(js, j)
		}
	}
	sort.SliceStable(js, func(i, k int) bool { return js[i].Data < js[k].Data })
	return a.Acervo.Chances(t, js[:min(len(js), 40)], x.Corte), nil
}

// avaliar guarda o resultado enquanto as temporadas instaladas não mudam.
func (a *App) avaliar(r *http.Request) (any, error) {
	v := a.Acervo.Instaladas()
	if len(v) == 0 {
		return nil, nada("Nenhuma temporada está instalada.")
	}
	chave := ""
	for _, ano := range v[:min(len(v), 6)] {
		m, _ := base.LerManifesto(filepath.Join(a.Acervo.Pasta, strconv.Itoa(ano)))
		chave += fmt.Sprint(ano, m.GeradoEm, ";")
	}
	a.avMu.Lock()
	defer a.avMu.Unlock()
	if a.av == nil || a.avChave != chave {
		var falta []string
		for ano := v[0] - 4; ano < v[0]; ano++ {
			if !slices.Contains(v, ano) {
				falta = append(falta, base.NomeTemporada(ano))
			}
		}
		if len(falta) > 0 {
			return nil, ruim("A avaliação compara o modelo com as quatro temporadas anteriores. Baixe em Tarefas e dados: %s.", strings.Join(falta, ", "))
		}
		x, err := a.Acervo.Avaliar(v[0])
		if err != nil {
			return nil, ruim("A avaliação não terminou: %s", err)
		}
		a.av, a.avChave = x, chave
	}
	return a.av, nil
}

func (a *App) estado(r *http.Request) (any, error) {
	v := a.Acervo.Instaladas()
	res := base.ComArquivo(a.Acervo.Pasta, "resumo.parquet")
	ts := []map[string]any{}
	for ano := tarefas.TemporadaAtual(time.Now()); ano >= base.PrimeiraTemporada; ano-- {
		x := map[string]any{"ano": ano, "nome": base.NomeTemporada(ano), "instalada": false, "resumo": slices.Contains(res, ano)}
		for _, i := range v {
			if i == ano {
				x["instalada"] = true
				m, _ := base.LerManifesto(filepath.Join(a.Acervo.Pasta, strconv.Itoa(ano)))
				x["dadosAte"], x["geradoEm"], x["avisos"], x["ausentes"], x["linhas"] = m.DadosAte, m.GeradoEm, m.Avisos, m.Ausentes, m.Linhas
			}
		}
		ts = append(ts, x)
	}
	return map[string]any{"versao": a.Versao, "temporadas": ts, "atual": tarefas.TemporadaAtual(time.Now()), "prefs": a.Loja.Prefs(), "rotinas": a.Agenda.Ligado(), "progresso": a.Agenda.Progresso(),
		"python": a.python() != "", "servico": a.Servico != nil && a.Servico.Ligado(), "fonte": base.FonteNome, "pasta": a.Loja.Pasta, "salva": a.Baixados != nil, "sistema": a.Sistema}, nil
}

func (a *App) painel(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
	ult := t.DadosAte(motor.Recorte{Fase: "TODAS", Corte: x.Corte})
	ref := x.Corte
	if ref == "" {
		ref = a.hoje(t)
	}
	dia, prox := []base.Jogo{}, []base.Jogo{}
	for i := range t.Jogos {
		j := t.Jogos[i]
		if j.Data == ref && (x.Corte == "" || !j.Final || j.Data <= x.Corte) {
			dia = append(dia, j)
		}
		if j.Data > ref && len(prox) < 12 {
			j.PC, j.PF, j.Final = 0, 0, false // nada depois do corte revela resultado
			if j.Data <= motor.Somar(ref, 3) {
				prox = append(prox, j)
			}
		}
	}
	rec, sem := []base.Jogo{}, []base.Jogo{}
	for i := len(t.Jogos) - 1; i >= 0 && len(rec) < 12; i-- {
		if j := t.Jogos[i]; j.Final && j.Data <= ult {
			rec = append(rec, j)
		} else if !j.Final && x.Corte == "" && j.Data < ref && j.Data >= motor.Somar(ref, -3) {
			sem = append(sem, j) // já devia ter terminado, e a fonte ainda não publicou
		}
	}
	al := []map[string]any{}
	if q, err := a.Loja.DB.Query("SELECT id,criado,texto,alvo,lido FROM alertas ORDER BY id DESC LIMIT 12"); err == nil {
		for q.Next() {
			var id, l int
			var c, s, v string
			q.Scan(&id, &c, &s, &v, &l)
			al = append(al, map[string]any{"id": id, "criado": c, "texto": s, "alvo": v, "lido": l == 1})
		}
		q.Close()
	}
	b := t.BoletimDia(ult, 0)
	return map[string]any{"ref": ref, "ultimo": ult, "hoje": dia, "proximos": prox, "recentes": rec, "semPlacar": sem, "destaques": b.Destaques, "classificacao": t.Classificacao(x.Corte), "alertas": al, "vivo": a.Agenda.Dia(), "placares": a.Agenda.Placares()}, nil
}

func (a *App) busca(r *http.Request) (any, error) {
	q := base.Normalizar(r.URL.Query().Get("q"))
	out := []map[string]any{}
	if len(q) < 2 {
		return out, nil
	}
	c := a.Acervo.Carreiras()
	type it struct {
		p    int
		v    map[string]any
		peso float64
	}
	var is []it
	pontuar := func(n string) int {
		n = base.Normalizar(n)
		switch {
		case n == q:
			return 0
		case strings.HasPrefix(n, q):
			return 1
		case strings.Contains(" "+n, " "+q):
			return 2
		case strings.Contains(n, q):
			return 3
		}
		ps := strings.Fields(q)
		for _, x := range ps {
			if !strings.Contains(" "+n, " "+x) {
				return -1
			}
		}
		return 4
	}
	for pid, rs := range c.PID {
		if p := pontuar(rs[0].Nome); p >= 0 {
			w := 0.
			for _, x := range rs {
				w += x.PTS
			}
			is = append(is, it{p, map[string]any{"tipo": "jogador", "id": pid, "nome": rs[len(rs)-1].Nome, "det": fmt.Sprintf("%s a %s", base.NomeTemporada(int(rs[0].Ano)), base.NomeTemporada(int(rs[len(rs)-1].Ano))), "ano": rs[len(rs)-1].Ano}, w})
		}
	}
	if t, x, err := a.temp(r); err == nil {
		for _, e := range t.Eq {
			if p := pontuar(e.Nome); p >= 0 || base.Normalizar(e.Sigla) == q {
				is = append(is, it{max(p, 0), map[string]any{"tipo": "equipe", "id": e.ID, "nome": e.Nome, "det": e.Sigla, "ano": t.Ano}, 1e9})
			}
		}
		n := 0
		sigs := strings.Fields(q)
		for i := len(t.Jogos) - 1; i >= 0 && n < 8; i-- {
			j := &t.Jogos[i]
			c, f := t.Eq[j.Casa], t.Eq[j.Fora]
			if c == nil || f == nil || !j.Final || (x.Corte != "" && j.Data > x.Corte) {
				continue
			}
			txt := base.Normalizar(c.Nome + " " + c.Sigla + " " + f.Nome + " " + f.Sigla + " " + motor.DataBR(j.Data) + " " + j.Data)
			ok := len(sigs) > 1 || strings.ContainsAny(q, "0123456789")
			for _, s := range sigs {
				ok = ok && (s == "x" || s == "vs" || strings.Contains(" "+txt, " "+s))
			}
			if ok {
				n++
				is = append(is, it{5, map[string]any{"tipo": "jogo", "id": j.ID, "nome": fmt.Sprintf("%s %d × %d %s", f.Sigla, j.PF, j.PC, c.Sigla), "det": motor.DataBR(j.Data), "ano": t.Ano}, float64(1000 - n)})
			}
		}
	}
	sort.Slice(is, func(i, j int) bool { return is[i].p < is[j].p || is[i].p == is[j].p && is[i].peso > is[j].peso })
	for _, i := range is[:min(20, len(is))] {
		out = append(out, i.v)
	}
	return out, nil
}

func (a *App) jogador(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
	pid := idDe(r)
	c := a.Acervo.Carreiras()
	rs := c.PID[pid]
	if len(rs) == 0 && len(t.AtuPID[pid]) == 0 {
		return nil, nada("Jogador não encontrado.")
	}
	// Só temporadas com participação confirmada podem ser escolhidas.
	anos := []int{}
	carr := []map[string]any{}
	for _, y := range rs {
		if x.Corte != "" && y.De > x.Corte {
			continue
		}
		if n := len(anos); n == 0 || anos[n-1] != int(y.Ano) {
			tem := false
			for _, z := range anos {
				tem = tem || z == int(y.Ano)
			}
			if !tem {
				anos = append(anos, int(y.Ano))
			}
		}
		if x.Corte != "" && y.Ate > x.Corte { // ainda em curso no corte: vem da temporada aberta
			continue
		}
		s := y.Soma()
		l := motor.Linha{PID: pid, Total: s}
		v := motor.Modo(motor.Valores(&l), "jogo")
		carr = append(carr, map[string]any{"ano": y.Ano, "fase": y.Fase, "time": y.Time, "sigla": y.Sigla, "idade": c.IdadeEm(pid, int(y.Ano)), "de": y.De, "ate": y.Ate,
			"v": map[string]any{"j": y.J, "min": motor.Num(v["min"]), "pts": motor.Num(v["pts"]), "reb": motor.Num(v["reb"]), "ast": motor.Num(v["ast"]), "stl": motor.Num(v["stl"]), "blk": motor.Num(v["blk"]), "tov": motor.Num(v["tov"]), "fg": motor.Num(v["fg"]), "fg3": motor.Num(v["fg3"]), "ft": motor.Num(v["ft"]), "ts": motor.Num(v["ts"])}})
	}
	sort.Ints(anos)
	part := false
	for _, y := range anos {
		part = part || y == t.Ano
	}
	out := map[string]any{"pid": pid, "nome": rs0(rs, t, pid), "anos": anos, "carreira": carr, "participou": part, "descricao": x.Descrever(t)}
	if e, ok := c.Draft[pid]; ok {
		out["draft"] = e
	}
	if !part {
		return out, nil
	}
	if b := t.Cad[pid]; b != nil {
		ref := x.Corte
		if ref == "" {
			ref = t.DadosAte(motor.Recorte{Fase: "TODAS"})
		}
		bio := *b
		if bio.Time = t.VinculoEm(pid, x.Corte); bio.Time != b.Time {
			bio.Aquisicao, bio.Camisa = "", "" // pertencem ao vínculo posterior ao corte
		}
		out["bio"] = bio
		out["idade"] = motor.Idade(b.Nasc, ref)
	}
	out["posicoes"] = t.Posicoes(pid)
	l := t.Linhas(x)[pid]
	if l != nil {
		ts := []map[string]any{}
		for _, tm := range l.Times {
			s := *l.PorTime[tm]
			v := motor.Valores(&motor.Linha{Total: s})
			ts = append(ts, map[string]any{"time": tm, "de": l.Datas[tm][0], "ate": l.Datas[tm][1], "v": motor.Limpar(motor.Modo(v, r.URL.Query().Get("modo")))})
		}
		out["times"] = ts
		for _, y := range t.Tabela(x, r.URL.Query().Get("modo")) {
			if y.PID == pid {
				out["v"] = y.V
			}
		}
		out["pct"] = t.PercentisDe(pid, x, r.URL.Query().Get("modo"), float64(minimo(t, x)))
	}
	js := []map[string]any{}
	for _, y := range t.Atuacoes(pid, x) {
		var s motor.Soma
		s.Add(y, false)
		j := t.JogoIdx[y.Jogo]
		js = append(js, map[string]any{"a": y, "data": j.Data, "fase": j.Fase, "casa": j.Casa == y.Time, "adv": motor.Adversario(j, y.Time), "venceu": (j.PC > j.PF) == (j.Casa == y.Time), "placar": fmt.Sprintf("%d–%d", max(j.PC, j.PF), min(j.PC, j.PF)), "gs": motor.Num(motor.GameScore(&s)), "ts": motor.Num(motor.TS(s.PTS, s.FGA, s.FTA))})
	}
	out["jogos"] = js
	ref := x.Corte
	if ref == "" {
		ref = a.hoje(t)
	}
	for _, s := range t.Situacoes(ref) {
		if s.PID == pid {
			out["lesao"] = s
		}
	}
	return out, nil
}

func rs0(rs []*motor.ResumoAno, t *motor.Temporada, pid int64) string {
	if len(rs) > 0 {
		return rs[len(rs)-1].Nome
	}
	return t.NomeDe(pid)
}

func (a *App) arquetipos(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
	m := float64(minimo(t, x))
	out := []map[string]any{}
	time := longo(r, "time")
	for _, l := range t.Tabela(x, "p36") {
		if n, ok := l.V["mint"].(float64); !ok || n < m || (time != 0 && l.Time != time) {
			continue
		}
		e, p := t.PerfisDe(l.PID, x, m)
		if len(e) == 0 {
			continue
		}
		out = append(out, map[string]any{"pid": l.PID, "nome": l.Nome, "time": l.Time, "pos": l.Pos, "idade": l.Idade, "alt": l.Alt, "perfis": e[:min(3, len(e))], "pct": p.P, "n": p.N, "min": l.V["mint"]})
		if time == 0 && len(out) >= 260 {
			break
		}
	}
	return map[string]any{"linhas": out, "minimo": m, "nomes": nomesArq()}, nil
}

func nomesArq() []string {
	var v []string
	for _, a := range motor.Arquetipos {
		v = append(v, a.Nome)
	}
	return v
}

func (a *App) equipe(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
	id := idDe(r)
	e := t.Eq[id]
	if e == nil {
		return nil, nada("Equipe não encontrada nesta temporada.")
	}
	out := map[string]any{"equipe": e, "descricao": x.Descrever(t)}
	eqs := t.Equipes(x)
	for i := range eqs {
		if eqs[i].Time == id {
			out["v"] = eqs[i].V
		}
	}
	out["liga"] = eqs
	js := []base.Jogo{}
	for _, j := range t.Jogos {
		if j.Casa == id || j.Fora == id {
			if x.Corte != "" && j.Data > x.Corte {
				j.PC, j.PF, j.Final = 0, 0, false
			}
			js = append(js, j)
		}
	}
	out["jogos"] = js
	el := []motor.LinhaTabela{}
	for _, l := range t.Tabela(x, r.URL.Query().Get("modo")) {
		for _, tm := range l.Times {
			if tm == id {
				el = append(el, l)
				break
			}
		}
	}
	out["elenco"] = el
	for _, l := range t.Classificacao(x.Corte) {
		if l.Time == id {
			out["class"] = l
		}
	}
	return out, nil
}

func (a *App) jogos(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
	q := r.URL.Query()
	de, ate, tm, tm2 := data(q.Get("de")), data(q.Get("ate")), longo(r, "time"), longo(r, "contra")
	out := []base.Jogo{}
	for _, j := range t.Jogos {
		if (de != "" && j.Data < de) || (ate != "" && j.Data > ate) || (tm != 0 && j.Casa != tm && j.Fora != tm) || (tm2 != 0 && j.Casa != tm2 && j.Fora != tm2) || (x.Fase != "TODAS" && j.Fase != x.Fase) {
			continue
		}
		if x.Corte != "" && j.Data > x.Corte {
			j.PC, j.PF, j.Final, j.Pror = 0, 0, false, 0
		}
		out = append(out, j)
	}
	return out, nil
}

func (a *App) ausencia(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
	pid, n := longo(r, "pid"), max(1, min(20, inteiro(r, "n", 5)))
	ref := x.Corte
	if ref == "" {
		ref = t.DadosAte(motor.Recorte{Fase: "TODAS"})
	}
	as := t.Atuacoes(pid, motor.Recorte{Fase: "TODAS", Corte: ref})
	if len(as) == 0 {
		return nil, ruim("O atleta não atuou até a data de corte.")
	}
	time := as[len(as)-1].Time
	out := []map[string]any{}
	cs, ss := 0., 0.
	for i := range t.Jogos {
		j := &t.Jogos[i]
		if j.Data <= ref || (j.Casa != time && j.Fora != time) || len(out) == n {
			continue
		}
		c, err := a.Acervo.PreverCom(t, j.ID, map[int64]int{pid: 1}, x.Corte)
		if err != nil {
			return nil, err
		}
		s, err := a.Acervo.PreverCom(t, j.ID, map[int64]int{pid: 0}, x.Corte)
		if err != nil {
			return nil, err
		}
		ch := func(p *motor.Previsao) float64 {
			v := p.Chance.(float64)
			if j.Fora == time {
				v = 100 - v
			}
			return v
		}
		cs += ch(c) / 100
		ss += ch(s) / 100
		out = append(out, map[string]any{"jogo": j.ID, "data": j.Data, "adv": motor.Adversario(j, time), "casa": j.Casa == time, "com": motor.Num(ch(c)), "sem": motor.Num(ch(s))})
	}
	return map[string]any{"jogos": out, "vitoriasCom": motor.Num(cs), "vitoriasSem": motor.Num(ss), "nome": t.NomeDe(pid), "time": time}, nil
}

func (a *App) capturas(r *http.Request) (any, error) {
	q, err := a.Loja.DB.Query(`SELECT c.jogo,c.janela,c.criada,c.inicio,c.antecedencia,c.modelo,c.corte,c.aovivo,c.chance,c.pc,c.pf,r.pc,r.pf,json_extract(c.dados,'$.jogo.casa'),json_extract(c.dados,'$.jogo.fora') FROM capturas c LEFT JOIN resultados r USING(jogo) ORDER BY c.id DESC LIMIT 400`)
	if err != nil {
		return nil, err
	}
	defer q.Close()
	out := []map[string]any{}
	n, br, ac, ma := 0., 0., 0., 0.
	for q.Next() {
		var jogo, jan, cr, ini, mod, corte string
		var ant, vivo int
		var ch, pc, pf float64
		var rc, rf *int
		var casa, fora int64
		if err := q.Scan(&jogo, &jan, &cr, &ini, &ant, &mod, &corte, &vivo, &ch, &pc, &pf, &rc, &rf, &casa, &fora); err != nil {
			return nil, err
		}
		x := map[string]any{"jogo": jogo, "janela": jan, "criada": cr, "inicio": ini, "antecedencia": ant, "modelo": mod, "corte": corte, "aovivo": vivo == 1, "chance": ch, "pc": pc, "pf": pf, "casa": casa, "fora": fora}
		if rc != nil {
			x["realC"], x["realF"] = *rc, *rf
			y := 0.
			if *rc > *rf {
				y = 1
			}
			if vivo == 0 {
				n++
				br += (ch/100 - y) * (ch/100 - y)
				if (ch > 50) == (y == 1) {
					ac++
				}
				d := pc - pf - float64(*rc-*rf)
				if d < 0 {
					d = -d
				}
				ma += d
			}
		}
		out = append(out, x)
	}
	return map[string]any{"linhas": out, "resumo": map[string]any{"n": n, "brier": motor.Num(motor.Div(br, n)), "acerto": motor.Num(100 * motor.Div(ac, n)), "mae": motor.Num(motor.Div(ma, n))}}, nil
}

func (a *App) draft(r *http.Request) (any, error) {
	ano := inteiro(r, "classe", 2025)
	corte := inteiro(r, "ate", a.Acervo.Instaladas()[0])
	c := a.Acervo.Carreiras()
	out := []map[string]any{}
	for pid, e := range c.Draft {
		if int(e.Ano) != ano {
			continue
		}
		var s motor.Soma
		n := 0
		for _, y := range c.Anuais(pid, corte) {
			s.Somar(y.S)
			n++
		}
		gs := motor.GameScore(&s)
		x := map[string]any{"pid": pid, "nome": e.Nome, "pick": e.Pick, "rod": e.Rod, "time": e.Time, "origem": e.Origem, "anos": n, "j": s.J, "total": motor.Num(gs), "jogo": motor.Num(motor.Div(gs, float64(s.J))), "pts": motor.Num(motor.Div(s.PTS, float64(s.J)))}
		out = append(out, x)
	}
	val := func(x map[string]any) float64 { v, _ := x["total"].(float64); return v }
	sort.Slice(out, func(i, j int) bool {
		if val(out[i]) != val(out[j]) {
			return val(out[i]) > val(out[j])
		}
		return out[i]["pick"].(int32) < out[j]["pick"].(int32)
	})
	for i := range out {
		out[i]["novo"] = i + 1
	}
	return map[string]any{"linhas": out, "metodo": "Reclassificação pela soma do Game Score na temporada regular até " + base.NomeTemporada(corte) + ". Favorece quem jogou mais temporadas."}, nil
}
