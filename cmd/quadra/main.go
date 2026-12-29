// Quadra NBA: aplicativo desktop para estudar a NBA.
package main

import (
	"context"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"time"

	"quadranba/internal/api"
	"quadranba/internal/atualiza"
	"quadranba/internal/loja"
	"quadranba/internal/motor"
	"quadranba/internal/tarefas"
	"quadranba/ui"
)

var Versao = "10.4.0"

func pastaUsuario() string {
	if p := os.Getenv("QUADRA_PASTA"); p != "" {
		return p
	}
	if p := os.Getenv("LOCALAPPDATA"); p != "" {
		return filepath.Join(p, "QuadraNBA")
	}
	p, _ := os.UserHomeDir()
	return filepath.Join(p, ".quadranba")
}

func main() {
	exe, _ := os.Executable()
	raiz := filepath.Dir(exe)
	dados := flag.String("dados", filepath.Join(raiz, "Dados"), "pasta da base histórica")
	servidor := flag.Bool("servidor", false, "só a API local, sem janela (testes)")
	porta := flag.Int("porta", 0, "porta da API local; 0 escolhe uma livre")
	segundo := flag.Bool("servico", false, "rotinas em segundo plano, sem janela")
	trocar := flag.Bool("trocar", false, "com -servico: assume o lugar da cópia que está rodando")
	versao := flag.Bool("versao", false, "mostra a versão")
	flag.Parse()
	if *versao {
		fmt.Println(Versao)
		return
	}
	pasta := pastaUsuario()
	os.MkdirAll(pasta, 0o755)
	if f, err := abrirLog(filepath.Join(pasta, "quadra.log")); err == nil {
		log.SetOutput(f)
		if !*servidor {
			os.Stderr = f
		}
	}
	comJanela := !*servidor && !*segundo
	if comJanela && !unica(pasta) {
		return
	}
	l, err := loja.Abrir(pasta)
	if err != nil {
		avisar("Não foi possível abrir o banco do Quadra NBA.\n\n" + err.Error() + "\n\nOs backups ficam em " + filepath.Join(pasta, "Backups"))
		os.Exit(1)
	}
	defer l.DB.Close()
	os.MkdirAll(*dados, 0o755)
	ab, _ := filepath.Abs(*dados)
	ac := motor.NovoAcervo(ab)
	motor.Economizar(700 << 20)
	if !*segundo { // a janela já abre; as temporadas antigas ganham as tabelas novas aos poucos
		go func() {
			if n, err := atualiza.Completar(raiz, ab, ac.Esquecer); err != nil {
				log.Println(err)
			} else if n > 0 {
				log.Printf("dados completados em %d temporadas", n)
			}
		}()
	}
	modo := "janela"
	if *segundo {
		modo = "serviço"
	}
	ag := tarefas.Nova(l, ac, fmt.Sprintf("%s %d-%d", modo, os.Getpid(), time.Now().UnixNano()%1e6))
	ag.Relat = api.BoletimHTML(Versao)
	ctx, parar := context.WithCancel(context.Background())
	defer parar()
	go ac.Repousar(ctx, 90*time.Second)

	if *segundo {
		if *trocar { // a cópia antiga vê o serviço desligado e termina em até dez segundos
			time.Sleep(espera + time.Second)
			var troca int64
			if l.Pref("servico.troca", &troca); troca == 0 { // desligado enquanto trocava
				return
			}
			if err := l.DefinirPref("servico.ligado", true); err != nil {
				log.Println("serviço:", err)
				return
			}
		}
		if !servicoUnico(pasta) {
			return
		}
		go ag.Rodar(ctx)
		novo := vigiar(l, exe, espera)
		parar()
		ag.Esperar()
		if novo {
			if err := reabrir(exe, "-servico"); err != nil {
				log.Println("serviço:", err)
			}
		}
		return
	}

	arq, _ := fs.Sub(ui.Arquivos, "web")
	app := &api.App{Versao: Versao, Acervo: ac, Loja: l, Agenda: ag, UI: arq, Runtime: filepath.Join(filepath.Dir(ab), "Runtime"), Servico: novoServico(l, exe)}
	url, srv, err := app.Ouvir(ctx, *porta)
	if err != nil {
		avisar("A API local não abriu: " + err.Error())
		os.Exit(1)
	}
	if !*servidor || os.Getenv("QUADRA_ROTINAS") == "1" {
		go ag.Rodar(ctx)
	}
	if *servidor {
		if p := os.Getenv("QUADRA_BAIXADOS"); p != "" { // testes: grava como a janela
			app.Baixados = func() (string, error) { return p, nil }
		}
		fmt.Println(url)
		select {}
	}
	reiniciar := false
	app.Reiniciar = func() { reiniciar = true; app.Fechar() }
	janela(url, pasta, app)
	parar()
	app.Encerrar()
	srv.Close()
	fim := make(chan struct{})
	go func() { ag.Esperar(); close(fim) }()
	select {
	case <-fim:
	case <-time.After(5 * time.Second):
	}
	if reiniciar { // a cópia nova espera esta terminar
		if err := reabrir(exe); err != nil {
			log.Println("reabrir:", err)
		}
	}
}

const espera = 10 * time.Second

// vigiar volta quando o usuário desliga o serviço (falso) ou quando o
// executável foi trocado por uma atualização (verdadeiro).
func vigiar(l *loja.Loja, exe string, cada time.Duration) bool {
	ini, _ := os.Stat(exe)
	var visto os.FileInfo
	for {
		time.Sleep(cada)
		var on bool
		if l.Pref("servico.ligado", &on); !on {
			return false
		}
		i, err := os.Stat(exe)
		if err != nil || ini == nil || igual(i, ini) {
			visto = nil
			continue
		}
		if visto != nil && igual(i, visto) { // duas leituras iguais: a cópia terminou
			return true
		}
		visto = i
	}
}

func igual(a, b os.FileInfo) bool { return a.Size() == b.Size() && a.ModTime().Equal(b.ModTime()) }

func abrirLog(p string) (*os.File, error) {
	if i, err := os.Stat(p); err == nil && i.Size() > 2<<20 {
		os.Rename(p, p+".1")
	}
	return os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
}
