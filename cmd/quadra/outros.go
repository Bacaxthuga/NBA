//go:build !windows

package main

import (
	"fmt"
	"os"

	"quadranba/internal/api"
	"quadranba/internal/loja"
)

func avisar(s string) { fmt.Fprintln(os.Stderr, s) }

func novoServico(*loja.Loja, string) api.Servico { return nil }

func janela(url, _ string, _ *api.App) {
	fmt.Println("A janela nativa só existe no Windows. Use -servidor. Endereço:", url)
}

func unica(string) bool { return true }

func servicoUnico(string) bool { return true }

func reabrir(string, ...string) error { return nil }
