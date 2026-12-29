package api

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"

	"quadranba/internal/base"
)

var (
	urlRE   = regexp.MustCompile(`(?i)\b[a-z][a-z0-9+.-]*://[^\s"'<>]+`)
	emailRE = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)
	chaveRE = regexp.MustCompile(`\b(sk-[A-Za-z0-9_-]{8,}|[A-Za-z0-9_-]{36,})`)
	pastaRE = regexp.MustCompile(`(?i)([a-z]:\\users\\|/home/|/users/)[^\\/\r\n"]+`)
)

// limpar tira de um texto o que identifica a pessoa ou dá acesso a algo dela:
// nome do usuário nas pastas, endereços completos, e-mails e chaves.
func limpar(s string) string {
	if h, err := os.UserHomeDir(); err == nil && len(h) > 3 {
		s = strings.ReplaceAll(s, h, "<pasta do usuário>")
	}
	s = urlRE.ReplaceAllStringFunc(s, func(u string) string {
		esq, resto, _ := strings.Cut(u, "://")
		host, _, _ := strings.Cut(resto, "/")
		if i := strings.LastIndex(host, "@"); i >= 0 {
			host = host[i+1:]
		}
		host, _, _ = strings.Cut(host, "?")
		return esq + "://" + host + "/…"
	})
	s = emailRE.ReplaceAllString(s, "<e-mail>")
	s = pastaRE.ReplaceAllString(s, "${1}<usuário>")
	return chaveRE.ReplaceAllString(s, "<chave>")
}

func fimDoArquivo(p string, n int64) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	i, err := f.Stat()
	if err != nil {
		return ""
	}
	b := make([]byte, min(n, i.Size()))
	k, _ := f.ReadAt(b, i.Size()-int64(len(b)))
	s := string(b[:k])
	if int64(len(b)) < i.Size() {
		_, s, _ = strings.Cut(s, "\n")
	}
	return strings.ToValidUTF8(s, "")
}

// diagnostico reúne o que ajuda a entender um problema. Não inclui listas,
// notas, favoritos nem qualquer conteúdo criado pela pessoa.
func (a *App) diagnostico(r *http.Request) (any, error) {
	var s strings.Builder
	l := func(f string, x ...any) { fmt.Fprintf(&s, f+"\n", x...) }
	sim := map[bool]string{true: "sim", false: "não"}
	l("Quadra NBA %s, %s/%s, %d núcleos", a.Versao, runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	l("Gerado em %s", time.Now().Format("02/01/2006 15:04:05 -07:00"))
	if i, err := os.Stat(filepath.Join(a.Loja.Pasta, "quadra.db")); err == nil {
		l("Banco pessoal: %.1f MB", float64(i.Size())/1e6)
	}
	l("Python do caderno: %s. Rotinas ligadas: %s. Serviço em segundo plano: %s.", sim[a.python() != ""], sim[a.Agenda.Ligado()], sim[a.Servico != nil && a.Servico.Ligado()])
	if a.Servico != nil && a.Servico.Ligado() {
		e := a.Servico.Estado()
		l("O serviço inicia por esta cópia: %s. O arquivo dele existe: %s.", sim[e.Aqui], sim[e.Existe])
	}
	l("\nTEMPORADAS INSTALADAS")
	for _, ano := range a.Acervo.Instaladas() {
		m, err := base.LerManifesto(filepath.Join(a.Acervo.Pasta, strconv.Itoa(ano)))
		if err != nil {
			l("%s: manifesto ilegível (%v)", base.NomeTemporada(ano), err)
			continue
		}
		l("%s: dados até %s, gerada em %s%s", base.NomeTemporada(ano), m.DadosAte, m.GeradoEm, map[bool]string{true: ", sem " + strings.Join(m.Ausentes, ", ")}[len(m.Ausentes) > 0])
	}
	if m, h := a.Agenda.Vivo.Recusa(); m != "" {
		l("\nAO VIVO\nEm %s %s. O placar passou a ser lido na ESPN, e a NBA volta a ser consultada depois de uma hora.", h.Format("02/01/2006 15:04"), m)
	}
	l("\nÚLTIMAS ROTINAS")
	if q, err := a.Loja.DB.Query("SELECT tarefa,inicio,estado,mensagem FROM execucoes ORDER BY id DESC LIMIT 30"); err == nil {
		for q.Next() {
			var t, i, e, m string
			if q.Scan(&t, &i, &e, &m) == nil {
				l("%s  %s: %s %s", i, t, e, m)
			}
		}
		q.Close()
	}
	l("\nREGISTRO DO APLICATIVO")
	reg := fimDoArquivo(filepath.Join(a.Loja.Pasta, "quadra.log"), 24<<10)
	if strings.TrimSpace(reg) == "" {
		reg = "Nenhuma falha registrada."
	}
	s.WriteString(reg)
	return map[string]string{"texto": limpar(s.String()), "nome": "Quadra_NBA_diagnostico_" + time.Now().Format("2006-01-02_1504") + ".txt"}, nil
}

func (a *App) licencas(r *http.Request) (any, error) {
	b, err := os.ReadFile(filepath.Join(filepath.Dir(a.Acervo.Pasta), "LICENCAS.txt"))
	if err != nil {
		return nil, nada("O arquivo LICENCAS.txt não está na pasta do aplicativo.")
	}
	return map[string]string{"texto": string(b)}, nil
}

// registrar guarda falhas da interface no registro local, já sem dados pessoais.
func (a *App) registrar(r *http.Request) (any, error) {
	var v struct{ Texto, Rota string }
	if err := corpo(r, &v); err != nil {
		return nil, err
	}
	t := strings.Map(func(c rune) rune {
		if c < ' ' {
			return ' '
		}
		return c
	}, v.Texto)
	log.Printf("interface (%.30q): %.600s", v.Rota, limpar(t))
	return map[string]bool{"ok": true}, nil
}
