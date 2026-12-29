package main

import (
	"runtime"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Janela comum com a classe e o título do aplicativo, sem o WebView2.
func janelaTeste(t *testing.T) uintptr {
	t.Helper()
	runtime.LockOSThread() // a janela só responde na thread que a criou
	t.Cleanup(runtime.UnlockOSThread)
	classe, _ := windows.UTF16PtrFromString("webview")
	nome, _ := windows.UTF16PtrFromString(titulo)
	proc := user32.NewProc("DefWindowProcW").Addr()
	wc := struct {
		Tam, Estilo                uint32
		Proc                       uintptr
		A, B                       int32
		Inst, Icone, Cursor, Fundo uintptr
		Menu, Classe               *uint16
		IconePeq                   uintptr
	}{Proc: proc, Classe: classe}
	wc.Tam = uint32(unsafe.Sizeof(wc))
	user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&wc)))
	h, _, err := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(classe)), uintptr(unsafe.Pointer(nome)), 0x00CF0000, 50, 50, 900, 600, 0, 0, 0, 0)
	if h == 0 {
		t.Fatal(err)
	}
	mostrar.Call(h, 1)
	t.Cleanup(func() { user32.NewProc("DestroyWindow").Call(h) })
	return h
}

func TestLugarDaJanela(t *testing.T) {
	h := janelaTeste(t)
	q := lugar{R: rect{80, 60, 80 + 820, 60 + 560}}
	q.aplicar(h)
	if g, ok := lugarDe(h); !ok || g != q {
		t.Fatalf("posição lida %+v, esperada %+v", g, q)
	}
	q.Max = true
	q.aplicar(h)
	if g, ok := lugarDe(h); !ok || g != q {
		t.Fatalf("maximizada: %+v, esperada %+v", g, q)
	}
	mostrar.Call(h, 6) // minimiza: continua valendo como maximizada
	if g, ok := lugarDe(h); !ok || g != q {
		t.Fatalf("minimizada: %+v, esperada %+v", g, q)
	}
	for _, r := range []rect{{0, 0, 100, 100}, {90000, 90000, 91000, 90800}} {
		if (lugar{R: r}).valido() {
			t.Errorf("%v não deveria valer: pequena demais ou fora dos monitores", r)
		}
	}
}

func TestJanelaUnica(t *testing.T) {
	p := t.TempDir()
	if !unica(p) {
		t.Fatal("a primeira abertura foi recusada")
	}
	h := janelaTeste(t)
	mostrar.Call(h, 6)
	i := time.Now()
	if unica(p) {
		t.Error("abriu uma segunda janela")
	}
	if v, _, _ := minimizada.Call(h); v != 0 {
		t.Error("a janela existente continuou minimizada")
	}
	if time.Since(i) > 5*time.Second {
		t.Error("demorou demais")
	}
	if !unica(t.TempDir()) {
		t.Error("outra pasta de dados pessoais deveria abrir")
	}
}

func TestCaminhoDoServico(t *testing.T) {
	for a, b := range map[string]string{
		`"C:\Meus Jogos\QuadraNBA.exe" -servico`: `C:\Meus Jogos\QuadraNBA.exe`,
		`C:\Q\QuadraNBA.exe -servico`:            `C:\Q\QuadraNBA.exe`,
		`C:\Q\QuadraNBA.exe`:                     `C:\Q\QuadraNBA.exe`,
	} {
		if r := caminhoDe(a); r != b {
			t.Errorf("%s deu %s", a, r)
		}
	}
}

// A barra precisa ser repintada na hora, sem perder o estado de foco nem mexer na janela.
func TestBarraNaoMexeNaJanela(t *testing.T) {
	h := janelaTeste(t)
	a, _ := lugarDe(h)
	f, _, _ := daFrente.Call()
	barra(h, true)
	barra(h, false)
	if b, _ := lugarDe(h); a != b {
		t.Errorf("a janela mudou de %+v para %+v", a, b)
	}
	if g, _, _ := daFrente.Call(); f != g {
		t.Error("o foco mudou")
	}
}

func TestPastaDownloads(t *testing.T) {
	if p, err := baixados(); err != nil || p == "" {
		t.Error(p, err)
	}
}
