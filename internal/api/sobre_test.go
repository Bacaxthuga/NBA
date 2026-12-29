package api

import (
	"strings"
	"testing"
)

func TestLimparDiagnostico(t *testing.T) {
	casos := map[string]string{
		`falha ao abrir C:\Users\Fulano da Silva\AppData\Local\QuadraNBA\quadra.db`: `falha ao abrir C:\Users\<usuário>\AppData\Local\QuadraNBA\quadra.db`,
		"Get https://site.exemplo.com/a/b?token=abc123: recusado":                   "Get https://site.exemplo.com/… recusado",
		"postgres://dono:senha123@banco.exemplo.com:5432/nba falhou":                "postgres://banco.exemplo.com:5432/… falhou",
		"aviso para pessoa@exemplo.com.br":                                          "aviso para <e-mail>",
		"chave sk-abcdefgh12345678 inválida":                                        "chave <chave> inválida",
	}
	for e, q := range casos {
		if g := limpar(e); g != q {
			t.Errorf("limpar(%q) = %q, esperado %q", e, g, q)
		}
	}
	if s := limpar("http://127.0.0.1:5000/0123456789abcdef0123456789abcdef01234567/api/x"); strings.Contains(s, "0123456789abcdef") {
		t.Error("o prefixo da sessão apareceu: " + s)
	}
}
