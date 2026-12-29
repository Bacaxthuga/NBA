package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"quadranba/internal/loja"
)

func TestVigiarServico(t *testing.T) {
	l, err := loja.Abrir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer l.DB.Close()
	exe := filepath.Join(t.TempDir(), "q.exe")
	os.WriteFile(exe, []byte("v1"), 0o755)
	l.DefinirPref("servico.ligado", true)
	fim := make(chan bool, 1)
	espera := func(quer bool) {
		t.Helper()
		select {
		case r := <-fim:
			if r != quer {
				t.Fatalf("deu %v", r)
			}
		case <-time.After(3 * time.Second):
			t.Fatal("não percebeu a mudança")
		}
	}
	go func() { fim <- vigiar(l, exe, 20*time.Millisecond) }()
	time.Sleep(100 * time.Millisecond)
	select {
	case <-fim:
		t.Fatal("terminou sem motivo")
	default:
	}
	os.Rename(exe, exe+".antigo") // como a atualização faz
	time.Sleep(60 * time.Millisecond)
	os.WriteFile(exe, []byte("versão 2"), 0o755)
	espera(true)
	go func() { fim <- vigiar(l, exe, 20*time.Millisecond) }()
	l.DefinirPref("servico.ligado", false)
	espera(false)
}
