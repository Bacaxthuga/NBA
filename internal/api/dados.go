package api

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"quadranba/internal/base"
	"quadranba/internal/motor"
	"quadranba/internal/relatorio"
	"quadranba/internal/tarefas"
)

//go:embed caderno_sql.py
var cadernoSQL []byte

// Tabelas que a API de leitura e as exportações oferecem.
var tabelasPub = []string{"tabela", "equipes", "classificacao", "jogos", "atuacoes", "arremessos", "posses", "lances", "jogadores", "impacto", "lesoes", "arbitros", "tecnicos", "draft", "confrontos", "jogadas", "rastreio", "esforco", "transacoes", "temporadas"}

func (a *App) linhasDe(t *motor.Temporada, x motor.Recorte, nome string) ([]string, func(func([]any)), error) {
	p := filepath.Join(a.Acervo.Pasta, strconv.Itoa(t.Ano), nome+".parquet")
	ate := x.Corte
	switch nome {
	case "tabela":
		ls := t.Tabela(x, "total")
		ks := []string{}
		if len(ls) > 0 {
			for k := range ls[0].V {
				ks = append(ks, k)
			}
		}
		sort.Strings(ks)
		return append([]string{"pid", "nome", "time", "pos", "idade"}, ks...), func(f func([]any)) {
			for _, l := range ls {
				v := []any{l.PID, l.Nome, l.Time, l.Pos, l.Idade}
				for _, k := range ks {
					v = append(v, l.V[k])
				}
				f(v)
			}
		}, nil
	case "equipes":
		ls := t.Equipes(x)
		ks := []string{}
		if len(ls) > 0 {
			for k := range ls[0].V {
				ks = append(ks, k)
			}
		}
		sort.Strings(ks)
		return append([]string{"time", "sigla", "nome"}, ks...), func(f func([]any)) {
			for _, l := range ls {
				v := []any{l.Time, l.Sigla, l.Nome}
				for _, k := range ks {
					v = append(v, l.V[k])
				}
				f(v)
			}
		}, nil
	case "classificacao":
		c, f := refletir(t.Classificacao(x.Corte), nil)
		return c, f, nil
	case "temporadas":
		c, f := refletir(a.Acervo.Carreiras().Todas, nil)
		return c, f, nil
	case "jogos":
		c, f := refletir(t.Jogos, func(j base.Jogo) bool { return ate == "" || j.Data <= ate })
		return c, f, nil
	case "atuacoes":
		c, f := refletir(t.Atu, func(v base.Atuacao) bool { return x.Visivel(t.JogoIdx[v.Jogo]) })
		return c, f, nil
	case "arremessos":
		v, err := t.Arremessos()
		c, f := refletir(v, func(v base.Arremesso) bool { return x.Visivel(t.JogoIdx[v.Jogo]) })
		return c, f, err
	case "posses":
		v, err := t.Posses()
		c, f := refletir(v, func(v base.Posse) bool { return x.Visivel(t.JogoIdx[v.Jogo]) })
		return c, f, err
	case "lances":
		v, err := t.Lances()
		c, f := refletir(v, func(v base.Lance) bool { return x.Visivel(t.JogoIdx[v.Jogo]) })
		return c, f, err
	case "jogadores":
		v, err := base.Ler[base.Jogador](p)
		c, f := refletir(v, nil)
		return c, f, err
	case "lesoes":
		c, f := refletir(t.Les, func(v base.Lesao) bool { return ate == "" || v.Data <= ate })
		return c, f, nil
	case "arbitros":
		c, f := refletir(t.Ofi, nil)
		return c, f, nil
	case "tecnicos":
		c, f := refletir(t.Tec, nil)
		return c, f, nil
	case "draft":
		c, f := refletir(t.Draft, nil)
		return c, f, nil
	case "esforco":
		v, err := base.Ler[base.Esforco](p)
		c, f := refletir(v, func(v base.Esforco) bool { return x.Visivel(t.JogoIdx[v.Jogo]) })
		return c, f, err
	case "transacoes":
		c, f := refletir(t.TransacoesAte(ate, 0, 0), nil)
		return c, f, nil
	case "impacto", "confrontos", "jogadas", "rastreio":
		if ate != "" {
			return nil, nil, ruim("Esta tabela é um total da temporada e não respeita a data de corte. Remova o corte para exportá-la.")
		}
		if nome == "impacto" {
			c, f := refletir(t.Imp, nil)
			return c, f, nil
		}
		if nome == "jogadas" {
			c, f := refletir(t.Avancado().Jogadas, nil)
			return c, f, nil
		}
		if nome == "rastreio" {
			c, f := refletir(t.Avancado().Rastreio, nil)
			return c, f, nil
		}
		c, f := refletir(t.Confrontos(), nil)
		return c, f, nil
	}
	return nil, nil, nada("Tabela desconhecida. Use: %s.", strings.Join(tabelasPub, ", "))
}

// refletir transforma uma lista de registros em colunas e linhas.
func refletir[T any](v []T, ok func(T) bool) ([]string, func(func([]any))) {
	tp := reflect.TypeFor[T]()
	if tp.Kind() == reflect.Pointer {
		tp = tp.Elem()
	}
	var cs []string
	var ix []int
	for i := 0; i < tp.NumField(); i++ {
		n, _, _ := strings.Cut(tp.Field(i).Tag.Get("json"), ",")
		if n != "" && n != "-" {
			cs, ix = append(cs, n), append(ix, i)
		}
	}
	return cs, func(f func([]any)) {
		for i := range v {
			if ok != nil && !ok(v[i]) {
				continue
			}
			x := reflect.Indirect(reflect.ValueOf(v[i]))
			l := make([]any, len(ix))
			for k, c := range ix {
				l[k] = x.Field(c).Interface()
			}
			f(l)
		}
	}
}

func escreverCSV(cs []string, f func(func([]any)), bom bool) []byte {
	var b bytes.Buffer
	if bom {
		b.WriteString("\ufeff") // o Excel reconhece os acentos
	}
	w := csv.NewWriter(&b)
	w.Write(cs)
	l := make([]string, len(cs))
	f(func(v []any) {
		for i, x := range v {
			l[i] = ""
			if x != nil {
				l[i] = fmt.Sprint(x)
			}
		}
		w.Write(l)
	})
	w.Flush()
	return b.Bytes()
}

func escreverJSON(cs []string, f func(func([]any))) ([]byte, error) {
	out := []map[string]any{}
	f(func(v []any) {
		m := make(map[string]any, len(cs))
		for i, c := range cs {
			m[c] = v[i]
		}
		out = append(out, m)
	})
	return json.Marshal(out)
}

func (a *App) rotasDados() {
	a.t("GET /api/exportar/{tabela}", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		n := r.PathValue("tabela")
		f := r.URL.Query().Get("formato")
		nome := fmt.Sprintf("quadra_%s_%d", n, t.Ano)
		if f == "parquet" {
			if x.Corte != "" {
				return nil, ruim("O Parquet traz a temporada inteira. Remova o corte ou exporte em CSV.")
			}
			p := filepath.Join(a.Acervo.Pasta, strconv.Itoa(t.Ano), filepath.Base(n)+".parquet")
			if n == "temporadas" {
				p = filepath.Join(a.Acervo.Pasta, strconv.Itoa(t.Ano), "resumo.parquet")
			}
			b, err := base.LerBytes(p)
			if err != nil {
				return nil, ruim("Esta tabela é calculada na hora. Exporte em CSV ou JSON.")
			}
			return arquivo{nome + ".parquet", "application/vnd.apache.parquet", b}, nil
		}
		cs, fn, err := a.linhasDe(t, x, n)
		if err != nil {
			return nil, err
		}
		if f == "json" {
			b, err := escreverJSON(cs, fn)
			return arquivo{nome + ".json", "application/json", b}, err
		}
		return arquivo{nome + ".csv", "text/csv; charset=utf-8", escreverCSV(cs, fn, true)}, nil
	})
	a.j("POST /api/relatorio/{formato}", func(r *http.Request) (any, error) {
		var d relatorio.Doc
		if err := corpo(r, &d); err != nil {
			return nil, err
		}
		if err := d.Validar(); err != nil {
			return nil, ruim("%s", err.Error())
		}
		d.Meta.Versao = a.Versao
		d.Meta.Gerado = time.Now().In(tarefas.Brasilia).Format("02/01/2006 15:04") + " (Brasília)"
		if d.Meta.Fonte == "" {
			d.Meta.Fonte = base.FonteNome
		}
		nome := strings.ReplaceAll(base.Normalizar(d.Titulo), " ", "-")
		var b []byte
		var err error
		f, tp := r.PathValue("formato"), ""
		switch f {
		case "pdf":
			tp = "application/pdf"
			b, err = d.PDF()
		case "xlsx":
			tp = "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
			b, err = d.XLSX()
		case "pptx":
			tp = "application/vnd.openxmlformats-officedocument.presentationml.presentation"
			b, err = d.PPTX()
		case "html":
			tp = "text/html; charset=utf-8"
			b = d.HTML()
		default:
			return nil, nada("Formato desconhecido.")
		}
		return arquivo{nome + "." + f, tp, b}, err
	})
	a.t("POST /api/sql", func(r *http.Request, t *motor.Temporada, x motor.Recorte) (any, error) {
		var p struct {
			SQL string `json:"sql"`
		}
		if err := corpo(r, &p); err != nil {
			return nil, err
		}
		return a.sql(r.Context(), t.Ano, p.SQL)
	})
	a.t("POST /api/perguntar", a.perguntar)
	a.j("GET /api/ia", func(r *http.Request) (any, error) {
		return map[string]any{"ollama": modelosOllama(enderecoOllama), "openai": os.Getenv("OPENAI_API_KEY") != "", "modeloOpenAI": os.Getenv("QUADRA_OPENAI_MODELO")}, nil
	})
	a.j("POST /api/ia/enviar", a.enviarIA)
	a.j("GET /api/integracao", func(r *http.Request) (any, error) { return a.integ.estado(), nil })
	a.j("POST /api/integracao/postgres", func(r *http.Request) (any, error) {
		u := os.Getenv("QUADRA_POSTGRES_URL")
		if u == "" {
			return nil, ruim("Defina a variável de ambiente QUADRA_POSTGRES_URL e abra o Quadra NBA de novo.")
		}
		n, err := replicar(r.Context(), u, a.Acervo.Pasta, inteiro(r, "ano", a.Acervo.Instaladas()[0]))
		if err != nil {
			return nil, ruim("A réplica falhou: %s", strings.ReplaceAll(err.Error(), u, "[endereço]"))
		}
		return map[string]int{"linhas": n}, nil
	})
}

// python localiza o interpretador do Runtime; fora do Windows usa o do sistema.
func (a *App) python() string {
	for _, p := range []string{filepath.Join(a.Runtime, "python", "python.exe"), os.Getenv("QUADRA_PYTHON")} {
		if p != "" && (runtime.GOOS == "windows" || filepath.Ext(p) != ".exe") {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	if runtime.GOOS != "windows" {
		if p, err := exec.LookPath("python3"); err == nil {
			return p
		}
	}
	return ""
}

func (a *App) sql(ctx context.Context, ano int, q string) (any, error) {
	py := a.python()
	if py == "" && a.Sistema != "" {
		return nil, ruim("As células SQL usam o DuckDB, que só acompanha a versão para Windows. As células de Python funcionam no celular.")
	}
	if py == "" {
		return nil, ruim("O caderno SQL usa a pasta Runtime, que não está ao lado do aplicativo. Baixe o pacote completo para ativá-lo.")
	}
	ab, err := filepath.Abs(a.Acervo.Pasta)
	if err != nil {
		return nil, err
	}
	ent, _ := json.Marshal(map[string]any{"dados": ab, "ano": ano, "sql": q, "limite": 1000})
	c, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, py, "-I", "-c", string(cadernoSQL))
	ocultar(cmd)
	cmd.Stdin = bytes.NewReader(ent)
	var o, e bytes.Buffer
	cmd.Stdout, cmd.Stderr = &o, &e
	if err := cmd.Run(); err != nil {
		if c.Err() == context.DeadlineExceeded {
			return nil, ruim("A consulta passou de 30 segundos e foi interrompida. Filtre os dados ou limite o resultado.")
		}
		if ctx.Err() != nil {
			return nil, ruim("Consulta cancelada.")
		}
		return nil, ruim("O DuckDB não abriu. Verifique a pasta Runtime.")
	}
	var v map[string]any
	if err := json.Unmarshal(o.Bytes(), &v); err != nil {
		return nil, err
	}
	if m, ok := v["erro"].(string); ok {
		return nil, ruim("%s", m)
	}
	return v, nil
}

// integracao é a API somente leitura, opcional, em porta fixa para Power BI, R e Excel.
type integracao struct {
	app  *App
	mu   sync.Mutex
	srv  *http.Server
	Erro string
}

type cfgInteg struct {
	Ativa bool   `json:"ativa"`
	Porta int    `json:"porta"`
	Chave string `json:"chave"`
}

func (i *integracao) cfg() cfgInteg {
	c := cfgInteg{Porta: 47810}
	i.app.Loja.Pref("integracao", &c)
	if c.Porta < 1024 || c.Porta > 65535 {
		c.Porta = 47810
	}
	if c.Chave == "" {
		c.Chave = aleatorio()
		i.app.Loja.DefinirPref("integracao", c)
	}
	return c
}

func (i *integracao) estado() any {
	c := i.cfg()
	i.mu.Lock()
	defer i.mu.Unlock()
	return map[string]any{"ativa": c.Ativa, "porta": c.Porta, "chave": c.Chave, "url": fmt.Sprintf("http://127.0.0.1:%d/v1/", c.Porta), "tabelas": tabelasPub, "erro": i.Erro, "postgres": os.Getenv("QUADRA_POSTGRES_URL") != ""}
}

func (i *integracao) aplicar() any {
	c := i.cfg()
	i.mu.Lock()
	if i.srv != nil {
		i.srv.Close()
		i.srv = nil
	}
	i.Erro = ""
	if c.Ativa {
		end := fmt.Sprintf("127.0.0.1:%d", c.Porta)
		l, err := net.Listen("tcp4", end)
		if err != nil {
			i.Erro = "A porta já está em uso. Escolha outra."
		} else {
			i.srv = &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { i.servir(w, r, end, c.Chave) })}
			go i.srv.Serve(l)
		}
	}
	i.mu.Unlock()
	return i.estado()
}

func (i *integracao) servir(w http.ResponseWriter, r *http.Request, host, chave string) {
	k := r.URL.Query().Get("chave")
	if k == "" {
		k = r.Header.Get("X-Quadra-Chave")
	}
	if r.Host != host || k != chave || r.Method != "GET" {
		responder(w, 403, map[string]string{"erro": "chave ou método recusado"})
		return
	}
	n, f, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/v1/"), ".")
	t, x, err := i.app.temp(r)
	if err == nil {
		var cs []string
		var fn func(func([]any))
		if cs, fn, err = i.app.linhasDe(t, x, n); err == nil {
			if f == "csv" {
				w.Header().Set("Content-Type", "text/csv; charset=utf-8")
				w.Write(escreverCSV(cs, fn, false))
				return
			}
			b, _ := escreverJSON(cs, fn)
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Write(b)
			return
		}
	}
	responder(w, 404, map[string]string{"erro": err.Error()})
}

func (a *App) Encerrar() {
	a.integ.mu.Lock()
	defer a.integ.mu.Unlock()
	if a.integ.srv != nil {
		a.integ.srv.Close()
	}
}
