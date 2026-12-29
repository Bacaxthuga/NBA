package api

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Formatos que as telas produzem. Nada fora desta lista é gravado.
var formatos = []string{".png", ".svg", ".csv", ".txt", ".json", ".ipynb", ".html", ".xlsx", ".pptx", ".pdf", ".zip", ".webm", ".mp4", ".quadra"}

// nomeLimpo devolve um nome de arquivo válido no Windows, ou vazio se o
// formato não for um dos exportados pelo programa.
func nomeLimpo(s string) string {
	s = strings.Map(func(c rune) rune {
		if c < ' ' || c == 0x7f || strings.ContainsRune(`<>:"/\|?*`, c) {
			return '_'
		}
		return c
	}, strings.ToValidUTF8(s, ""))
	ext := strings.ToLower(filepath.Ext(s))
	if !slices.Contains(formatos, ext) {
		return ""
	}
	n := strings.Trim(s[:len(s)-len(ext)], ". ")
	if r := []rune(n); len(r) > 120 {
		n = strings.TrimRight(string(r[:120]), ". ")
	}
	base, _, _ := strings.Cut(strings.ToUpper(n), ".")
	if n == "" || slices.Contains([]string{"CON", "PRN", "AUX", "NUL"}, base) || len(base) == 4 && (strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT")) {
		n = "_" + n
	}
	return n + ext
}

// gravarNovo grava sem nunca substituir um arquivo que já existe: o segundo
// vira "nome (2)", como nos navegadores. O nome final só aparece completo.
func gravarNovo(pasta, nome string, r io.Reader) (string, error) {
	tmp, err := os.CreateTemp(pasta, ".quadra-*.parcial")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	_, err = io.Copy(tmp, r)
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return "", err
	}
	ext := filepath.Ext(nome)
	for i := 1; i < 1000; i++ {
		p := filepath.Join(pasta, nome)
		if i > 1 {
			p = filepath.Join(pasta, fmt.Sprintf("%s (%d)%s", strings.TrimSuffix(nome, ext), i, ext))
		}
		f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644) // reserva o nome
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		f.Close()
		if err := os.Rename(tmp.Name(), p); err != nil {
			os.Remove(p)
			return "", err
		}
		return p, nil
	}
	return "", errors.New("já existem arquivos demais com este nome")
}

// salvarArquivo grava em Downloads o que a tela exportou e responde só depois
// de o arquivo existir. Vale na janela do aplicativo; no navegador, o próprio
// navegador baixa.
func (a *App) salvarArquivo(r *http.Request) (any, error) {
	if a.Baixados == nil {
		return nil, ruim("Fora do aplicativo, o navegador salva o arquivo.")
	}
	nome := nomeLimpo(r.URL.Query().Get("nome"))
	if nome == "" {
		return nil, ruim("Este formato de arquivo não é exportado pelo programa.")
	}
	pasta, err := a.Baixados()
	if err != nil {
		return nil, ruim("O Windows não informou a pasta Downloads.")
	}
	p, err := gravarNovo(pasta, nome, r.Body)
	if err != nil {
		var pe *os.PathError
		if errors.As(err, &pe) { // sem o caminho, que tem o nome da pessoa
			err = pe.Err
		}
		return nil, ruim("Não foi possível salvar em Downloads: %s.", err)
	}
	a.salvosMu.Lock()
	a.salvos = append(a.salvos, p)
	a.salvosMu.Unlock()
	return map[string]string{"nome": filepath.Base(p), "caminho": p}, nil
}

// mostrarArquivo abre a pasta no Explorador, só para arquivos que esta sessão gravou.
func (a *App) mostrarArquivo(r *http.Request) (any, error) {
	var x struct {
		Caminho string `json:"caminho"`
	}
	if err := corpo(r, &x); err != nil {
		return nil, err
	}
	a.salvosMu.Lock()
	ok := slices.Contains(a.salvos, x.Caminho)
	a.salvosMu.Unlock()
	if !ok || a.Mostrar == nil {
		return nil, ruim("Este arquivo não foi salvo nesta sessão.")
	}
	if _, err := os.Stat(x.Caminho); err != nil {
		return nil, nada("O arquivo foi movido ou apagado.")
	}
	return map[string]bool{"ok": true}, a.Mostrar(x.Caminho)
}
