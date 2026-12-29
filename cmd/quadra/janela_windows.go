package main

import (
	"fmt"
	"hash/fnv"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"quadranba/internal/api"
	"quadranba/internal/loja"
)

var (
	user32       = windows.NewLazySystemDLL("user32.dll")
	getLong      = user32.NewProc("GetWindowLongPtrW")
	setLong      = user32.NewProc("SetWindowLongPtrW")
	setPos       = user32.NewProc("SetWindowPos")
	getRect      = user32.NewProc("GetWindowRect")
	monitorDe    = user32.NewProc("MonitorFromWindow")
	infoMonitor  = user32.NewProc("GetMonitorInfoW")
	dpiConsc     = user32.NewProc("SetProcessDpiAwarenessContext")
	postMensagem = user32.NewProc("PostMessageW")
	getPlace     = user32.NewProc("GetWindowPlacement")
	setPlace     = user32.NewProc("SetWindowPlacement")
	monitorRet   = user32.NewProc("MonitorFromRect")
	enviar       = user32.NewProc("SendMessageW")
	daFrente     = user32.NewProc("GetForegroundWindow")
	donoJanela   = user32.NewProc("GetWindowThreadProcessId")
	acharJanela  = user32.NewProc("FindWindowW")
	mostrar      = user32.NewProc("ShowWindow")
	minimizada   = user32.NewProc("IsIconic")
	frente       = user32.NewProc("SetForegroundWindow")
	dwmAtributo  = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
)

const titulo = "Quadra NBA"

// posicao segue a estrutura WINDOWPLACEMENT.
type posicao struct {
	Tam, Flags, Mostra uint32
	Min, Max           [2]int32
	Normal             rect
}

// lugar é o que fica guardado entre uma abertura e outra.
type lugar struct {
	R   rect `json:"r"`
	Max bool `json:"max"`
}

func (l lugar) valido() bool {
	if l.R.R-l.R.L < 400 || l.R.B-l.R.T < 300 {
		return false
	}
	m, _, _ := monitorRet.Call(uintptr(unsafe.Pointer(&l.R)), 0) // 0: nulo se nenhum monitor atual a mostra
	return m != 0
}

func (l lugar) aplicar(h uintptr) {
	p, ok := lerPosicao(h)
	if !ok {
		return
	}
	p.Flags, p.Normal, p.Mostra = 0, l.R, 1
	if l.Max {
		p.Mostra = 3
	}
	setPlace.Call(h, uintptr(unsafe.Pointer(&p)))
}

// lugarDe lê onde a janela está. Minimizada, vale o estado que tinha antes
// (Flags 2: estava maximizada).
func lugarDe(h uintptr) (lugar, bool) {
	p, ok := lerPosicao(h)
	l := lugar{p.Normal, p.Mostra == 3 || p.Mostra == 2 && p.Flags&2 != 0}
	return l, ok && l.valido()
}

func lerPosicao(h uintptr) (posicao, bool) {
	var p posicao
	p.Tam = uint32(unsafe.Sizeof(p))
	r, _, _ := getPlace.Call(h, uintptr(unsafe.Pointer(&p)))
	return p, r != 0
}

// unica devolve falso quando outra janela do Quadra com os mesmos dados
// pessoais já está aberta, depois de trazê-la para a frente. Se a outra está
// terminando, espera por ela.
func unica(pasta string) bool {
	for range 40 {
		if reservar("", pasta) {
			return true
		}
		if h := janelaQuadra(); h != 0 {
			if v, _, _ := minimizada.Call(h); v != 0 {
				mostrar.Call(h, 9) // SW_RESTORE
			}
			frente.Call(h)
			return false
		}
		time.Sleep(250 * time.Millisecond)
	}
	return true
}

// servicoUnico espera a cópia anterior do serviço terminar, por até 15 s.
func servicoUnico(pasta string) bool {
	for range 60 {
		if reservar("servico-", pasta) {
			return true
		}
		time.Sleep(250 * time.Millisecond)
	}
	return false
}

// reservar cria a trava deste programa para a pasta de dados pessoais. Ela
// some sozinha quando o processo termina.
func reservar(tipo, pasta string) bool {
	n := fnv.New64a()
	n.Write([]byte(strings.ToLower(filepath.Clean(pasta))))
	nome, _ := windows.UTF16PtrFromString(fmt.Sprintf(`Local\QuadraNBA-%s%x`, tipo, n.Sum64()))
	m, err := windows.CreateMutex(nil, false, nome)
	if err == nil || m == 0 { // sem trava não dá para saber: segue normalmente
		return true
	}
	windows.CloseHandle(m)
	return false
}

func janelaQuadra() uintptr {
	classe, _ := windows.UTF16PtrFromString("webview")
	t, _ := windows.UTF16PtrFromString(titulo)
	h, _, _ := acharJanela.Call(uintptr(unsafe.Pointer(classe)), uintptr(unsafe.Pointer(t)))
	return h
}

// aoNascer chama f assim que a janela deste processo existe, antes de o
// WebView2 carregar. Sem isso ela aparece um instante no tamanho padrão.
func aoNascer(f func(h uintptr)) {
	for range 1000 {
		if h := janelaQuadra(); h != 0 {
			var pid uint32
			donoJanela.Call(h, uintptr(unsafe.Pointer(&pid)))
			if pid == windows.GetCurrentProcessId() {
				f(h)
				return
			}
		}
		time.Sleep(2 * time.Millisecond)
	}
}

// barra pinta a barra de título clara ou escura, no Windows 10 2004 em diante.
func barra(h uintptr, escuro bool) {
	v := uint32(0)
	if escuro {
		v = 1
	}
	if dwmAtributo.Find() != nil {
		return
	}
	dwmAtributo.Call(h, 20, uintptr(unsafe.Pointer(&v)), 4)
	// O Windows 10 só repinta a barra quando a janela ganha ou perde o foco:
	// avisa que mudou e que voltou.
	const ncAtiva = 0x0086
	ativa, outra := uintptr(0), uintptr(1)
	if f, _, _ := daFrente.Call(); f == h {
		ativa, outra = 1, 0
	}
	enviar.Call(h, ncAtiva, outra, 0)
	enviar.Call(h, ncAtiva, ativa, 0)
	setPos.Call(h, 0, 0, 0, 0, 0, 0x0001|0x0002|0x0004|0x0010|0x0020) // só a moldura
}

// reabrir inicia outra cópia do programa, solta desta.
func reabrir(exe string, args ...string) error {
	c := exec.Command(exe, args...)
	if len(args) > 0 {
		c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.DETACHED_PROCESS}
	}
	return c.Start()
}

func baixados() (string, error) { return windows.KnownFolderPath(windows.FOLDERID_Downloads, 0) }

func mostrarNaPasta(p string) error {
	w, err := windows.GetSystemWindowsDirectory()
	if err != nil {
		return err
	}
	c := exec.Command(filepath.Join(w, "explorer.exe"))
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + p + `"`} // nomes de arquivo não têm aspas
	return c.Start()
}

func avisar(s string) {
	t, _ := windows.UTF16PtrFromString(s)
	c, _ := windows.UTF16PtrFromString("Quadra NBA")
	windows.MessageBox(0, t, c, windows.MB_ICONWARNING)
}

type rect struct{ L, T, R, B int32 }

func janela(url, pasta string, app *api.App) {
	if dpiConsc.Find() == nil {
		dpiConsc.Call(^uintptr(3)) // por monitor, versão 2
	}
	app.Baixados, app.Mostrar = baixados, mostrarNaPasta
	var tema string
	app.Loja.Pref("tema", &tema)
	var g lugar
	app.Loja.Pref("janela", &g)
	go aoNascer(func(h uintptr) {
		if tema != "" {
			barra(h, tema == "escuro")
		}
		if g.valido() {
			g.aplicar(h)
		}
	})
	w := webview2.NewWithOptions(webview2.WebViewOptions{Debug: os.Getenv("QUADRA_DEPURAR") == "1", AutoFocus: true, DataPath: filepath.Join(pasta, "WebView2"),
		WindowOptions: webview2.WindowOptions{Title: titulo, Width: 1360, Height: 860, IconId: 1, Center: true}})
	if w == nil {
		avisar("O Microsoft Edge WebView2 não está instalado.\n\nInstale o WebView2 Runtime pelo site da Microsoft (developer.microsoft.com/microsoft-edge/webview2) e abra o Quadra NBA de novo.")
		return
	}
	defer w.Destroy()
	h := uintptr(w.Window())
	var estilo uintptr
	var antes rect
	cheia := false
	const gwlStyle = ^uintptr(15)                              // -16
	app.Fechar = func() { postMensagem.Call(h, 0x0010, 0, 0) } // WM_CLOSE
	app.Tela = func(on bool) {
		w.Dispatch(func() {
			if on == cheia {
				return
			}
			cheia = on
			if on {
				estilo, _, _ = getLong.Call(h, gwlStyle)
				getRect.Call(h, uintptr(unsafe.Pointer(&antes)))
				m, _, _ := monitorDe.Call(h, 2)
				mi := struct {
					Tam       uint32
					Mon, Trab rect
					Flags     uint32
				}{}
				mi.Tam = uint32(unsafe.Sizeof(mi))
				infoMonitor.Call(m, uintptr(unsafe.Pointer(&mi)))
				setLong.Call(h, gwlStyle, estilo&^0x00CF0000)
				setPos.Call(h, 0, uintptr(mi.Mon.L), uintptr(mi.Mon.T), uintptr(mi.Mon.R-mi.Mon.L), uintptr(mi.Mon.B-mi.Mon.T), 0x0020|0x0004)
				return
			}
			setLong.Call(h, gwlStyle, estilo)
			setPos.Call(h, 0, uintptr(antes.L), uintptr(antes.T), uintptr(antes.R-antes.L), uintptr(antes.B-antes.T), 0x0020|0x0004)
		})
	}
	app.Tema = func(escuro bool) {
		w.Dispatch(func() { barra(h, escuro) })
	}
	w.SetSize(720, 520, webview2.HintMin)
	if n, ok := lugarDe(h); g.valido() && (!ok || n != g) {
		g.aplicar(h)
	}
	guardar := func() {
		if n, ok := lugarDe(h); ok && !cheia && n != g {
			g = n
			app.Loja.DefinirPref("janela", g)
		}
	}
	fim := make(chan struct{})
	go func() { // a posição é lida a cada poucos segundos, porque ao fechar a janela já não existe
		for {
			select {
			case <-fim:
				return
			case <-time.After(1500 * time.Millisecond):
				w.Dispatch(guardar)
			}
		}
	}()
	w.Navigate(url)
	w.Run()
	close(fim)
}

type servico struct {
	l   *loja.Loja
	exe string
}

const chaveRun = `Software\Microsoft\Windows\CurrentVersion\Run`

func novoServico(l *loja.Loja, exe string) api.Servico {
	s := &servico{l, exe}
	if e := s.Estado(); s.Ligado() && e.Caminho != "" && !e.Existe { // a pasta antiga foi movida ou apagada
		if err := s.ligar(); err != nil {
			log.Println("serviço:", err)
		}
	}
	return s
}

func (s *servico) Ligado() bool {
	var on bool
	s.l.Pref("servico.ligado", &on)
	return on || s.trocando()
}

func (s *servico) trocando() bool {
	var t int64
	s.l.Pref("servico.troca", &t)
	d := time.Since(time.Unix(t, 0))
	return d >= 0 && d < espera+5*time.Second
}

// Estado lê do Windows por qual cópia o serviço inicia.
func (s *servico) Estado() api.EstadoServico {
	e := api.EstadoServico{Trocando: s.trocando()}
	k, err := registry.OpenKey(registry.CURRENT_USER, chaveRun, registry.QUERY_VALUE)
	if err != nil {
		return e
	}
	defer k.Close()
	v, _, err := k.GetStringValue("QuadraNBA")
	if err != nil {
		return e
	}
	e.Caminho = caminhoDe(v)
	e.Aqui = strings.EqualFold(filepath.Clean(e.Caminho), filepath.Clean(s.exe))
	_, err = os.Stat(e.Caminho)
	e.Existe = err == nil
	return e
}

// caminhoDe tira o executável da linha de comando guardada no Windows.
func caminhoDe(v string) string {
	if r, ok := strings.CutPrefix(v, `"`); ok {
		v, _, _ = strings.Cut(r, `"`)
		return v
	}
	v, _, _ = strings.Cut(v, " -")
	return v
}

// Definir liga as rotinas na entrada da sessão do Windows ou as desliga. O
// processo em segundo plano percebe a mudança em até dez segundos e termina.
// Ligar por outra cópia do programa troca a que estava em uso por esta.
func (s *servico) Definir(on bool) error {
	if on {
		return s.ligar()
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, chaveRun, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if err := k.DeleteValue("QuadraNBA"); err != nil && err != registry.ErrNotExist {
		return err
	}
	s.l.DefinirPref("servico.troca", 0)
	return s.l.DefinirPref("servico.ligado", false)
}

func (s *servico) ligar() error {
	e := s.Estado()
	estava := s.Ligado()
	if estava && (e.Aqui || e.Trocando) {
		return nil
	}
	k, _, err := registry.CreateKey(registry.CURRENT_USER, chaveRun, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if err := k.SetStringValue("QuadraNBA", `"`+s.exe+`" -servico`); err != nil {
		return err
	}
	if !estava {
		if err := s.l.DefinirPref("servico.ligado", true); err != nil {
			return err
		}
		return reabrir(s.exe, "-servico")
	}
	if err := s.l.DefinirPref("servico.troca", time.Now().Unix()); err != nil {
		return err
	}
	if err := s.l.DefinirPref("servico.ligado", false); err != nil {
		return err
	}
	return reabrir(s.exe, "-servico", "-trocar")
}
