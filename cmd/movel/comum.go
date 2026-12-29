//go:build (android || ios) && cgo

// Biblioteca nativa do aplicativo para celular. O mesmo motor e a mesma tela do
// Windows; a parte em Java (Android) ou Swift (iPhone) só abre a janela e
// entrega os caminhos do aparelho.
package main

import (
	"context"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
	_ "time/tzdata"

	"quadranba/internal/api"
	"quadranba/internal/base"
	"quadranba/internal/loja"
	"quadranba/internal/motor"
	"quadranba/internal/tarefas"
	"quadranba/ui"
)

var Versao = "0"

var (
	mu  sync.Mutex
	url string
	app *api.App

	medida atomic.Bool // rede com cobrança por uso
	oculto atomic.Bool // aplicativo fora da tela
)

func main() {}

// iniciar abre tudo uma única vez por processo. Em caso de falha, devolve
// "ERRO: " e o motivo.
func iniciar(sistema, pacote, prefixo, pasta, saida, fuso string) string {
	mu.Lock()
	defer mu.Unlock()
	if url == "" {
		u, err := abrir(sistema, pacote, prefixo, pasta, saida, fuso)
		if err != nil {
			log.Println("abertura:", err)
			return "ERRO: " + err.Error()
		}
		url = u
	}
	return url
}

// abrir prepara o banco, as temporadas do pacote e a API local, e devolve o endereço da tela.
func abrir(sistema, pacote, prefixo, pasta, saida, fuso string) (string, error) {
	if z, err := time.LoadLocation(fuso); err == nil {
		time.Local = z
	}
	for _, p := range []string{pasta, saida, filepath.Join(pasta, "Dados")} {
		if err := os.MkdirAll(p, 0o700); err != nil {
			return "", err
		}
	}
	os.Setenv("TMPDIR", saida)
	if f, err := os.OpenFile(filepath.Join(pasta, "quadra.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600); err == nil {
		log.SetOutput(f)
	}
	l, err := loja.Abrir(pasta)
	if err != nil {
		return "", err
	}
	dados := filepath.Join(pasta, "Dados")
	if err := base.UsarPacote(pacote, prefixo, dados); err != nil {
		log.Println("temporadas do pacote:", err)
	}
	ac := motor.NovoAcervo(dados)
	ac.Limite = 2
	motor.Economizar(320 << 20)
	go ac.Repousar(context.Background(), 60*time.Second)
	ag := tarefas.Nova(l, ac, "celular")
	aberto := time.Now()
	ag.Adiar = func(id string) bool { // no começo, o processador é da tela; só o placar roda
		return oculto.Load() || id == "base" && medida.Load() || id != "aovivo" && time.Since(aberto) < 45*time.Second
	}
	ag.Relat = api.BoletimHTML(Versao)
	arq, _ := fs.Sub(ui.Arquivos, "web")
	app = &api.App{Versao: Versao, Sistema: sistema, Acervo: ac, Loja: l, Agenda: ag, UI: arq,
		Baixados: func() (string, error) { return saida, nil }}
	u, _, err := app.Ouvir(context.Background(), 0)
	if err != nil {
		return "", err
	}
	go ag.Rodar(context.Background())
	return u, nil
}
