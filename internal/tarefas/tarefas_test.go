package tarefas

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"quadranba/internal/aovivo"
	"quadranba/internal/base"
	"quadranba/internal/loja"
	"quadranba/internal/motor"
)

func TestDuasAgendasNaoRepetem(t *testing.T) {
	p, d := t.TempDir(), t.TempDir()
	var g [2]*Agenda
	for i, dono := range []string{"janela", "servico"} {
		l, err := loja.Abrir(p)
		if err != nil {
			t.Fatal(err)
		}
		defer l.DB.Close()
		g[i] = Nova(l, motor.NovoAcervo(d), dono)
	}
	// A segunda agenda encontra a reserva da primeira e não executa.
	if !g[0].Loja.Reservar("backup", "janela", time.Minute) || g[1].Iniciar(context.Background(), "backup") {
		t.Fatal("tarefa duplicada")
	}
	g[0].Loja.Liberar("backup", "janela")
	n := 0
	for _, x := range g {
		if x.Iniciar(context.Background(), "backup") {
			n++
		}
	}
	g[0].Esperar()
	g[1].Esperar()
	var c int
	g[0].Loja.DB.QueryRow("SELECT count(*) FROM execucoes WHERE tarefa='backup' AND estado='concluída'").Scan(&c)
	if n == 0 || c != n {
		t.Errorf("%d inícios e %d execuções", n, c)
	}
}

func TestCancelarEFalhar(t *testing.T) {
	l, _ := loja.Abrir(t.TempDir())
	defer l.DB.Close()
	g := Nova(l, motor.NovoAcervo(t.TempDir()), "janela")
	ctx, c := context.WithCancel(context.Background())
	c()
	base.Cliente.Transport = nil
	g.Iniciar(ctx, "base")
	g.Esperar()
	var e string
	l.DB.QueryRow("SELECT estado FROM execucoes ORDER BY id DESC").Scan(&e)
	if e != "cancelada" {
		t.Errorf("estado %q", e)
	}
	g.Iniciar(context.Background(), "medias") // sem base instalada, falha com motivo
	g.Esperar()
	var m, prox string
	l.DB.QueryRow("SELECT estado,mensagem FROM execucoes ORDER BY id DESC").Scan(&e, &m)
	l.DB.QueryRow("SELECT proxima FROM tarefas WHERE id='medias'").Scan(&prox)
	if e != "falhou" || m == "" || prox == "" {
		t.Errorf("%q %q %q", e, m, prox)
	}
}

func TestCapturaAntesDoInicio(t *testing.T) {
	l, _ := loja.Abrir(t.TempDir())
	defer l.DB.Close()
	ini := time.Date(2026, 12, 29, 0, 30, 0, 0, time.UTC)
	p := &motor.Previsao{Jogo: base.Jogo{ID: "1"}, Chance: 55.}
	if RegistrarCaptura(l, p, "10min", ini, ini, false) == nil || RegistrarCaptura(l, p, "10min", ini.Add(time.Minute), ini, false) == nil {
		t.Error("registrou depois do início")
	}
	if err := RegistrarCaptura(l, p, "10min", ini.Add(-9*time.Minute), ini, false); err != nil {
		t.Error(err)
	}
	var a int
	l.DB.QueryRow("SELECT antecedencia FROM capturas").Scan(&a)
	if a != 9 {
		t.Errorf("antecedência %d", a)
	}
}

// Percorre as janelas de um dia real com relógio simulado.
func TestCapturasDoDia(t *testing.T) {
	d := os.Getenv("QUADRA_DADOS")
	if d == "" {
		d = filepath.Join("..", "..", "Dados")
	}
	a := motor.NovoAcervo(d)
	s, err := a.Abrir(2026)
	if err != nil {
		t.Skip("temporada 2026–27 não instalada")
	}
	var alvo *base.Jogo
	for i := range s.Jogos {
		if j := &s.Jogos[i]; !j.Final && j.Inicio != "" {
			alvo = j
			break
		}
	}
	if alvo == nil {
		t.Skip("não há jogo futuro na base")
	}
	ini, _ := time.Parse("2006-01-02T15:04Z07:00", alvo.Inicio)
	l, _ := loja.Abrir(t.TempDir())
	defer l.DB.Close()
	g := Nova(l, a, "janela")
	for _, f := range []time.Duration{25 * time.Hour, 23 * time.Hour, 11 * time.Hour, 5 * time.Hour, 5 * time.Hour, 9 * time.Minute, -time.Minute} {
		g.Agora = func() time.Time { return ini.Add(-f) }
		if _, _, err := g.capturar(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	var n, m int
	l.DB.QueryRow("SELECT count(*), min(antecedencia) FROM capturas WHERE jogo=?", alvo.ID).Scan(&n, &m)
	if n != 4 || m <= 0 {
		t.Errorf("%d capturas, menor antecedência %d", n, m)
	}
}

func TestFaltou(t *testing.T) {
	if s := faltou(2023, []string{"transacoes"}); s != "" {
		t.Error("cobrou uma tabela que ainda não existia:", s)
	}
	if s := faltou(2026, []string{"transacoes", "lesoes"}); s != "notas de movimentação, boletins de lesão" {
		t.Error(s)
	}
	if s := faltou(2016, []string{"lesoes", "confrontos", "elencos"}); s != "elencos" {
		t.Error(s)
	}
}

// Placares finais continuam disponíveis quando a leitura passa para o dia seguinte,
// e um jogo encerrado reabre depois de reiniciar o programa.
func TestPlacaresDosUltimosDias(t *testing.T) {
	l, err := loja.Abrir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer l.DB.Close()
	g := Nova(l, motor.NovoAcervo(t.TempDir()), "janela")
	j := func(id string, st int) aovivo.JogoVivo {
		return aovivo.JogoVivo{ID: id, Status: st, PC: 100, PF: 90, Evento: "4" + id}
	}
	g.GuardarDia(&aovivo.Dia{Data: "2026-12-20", Jogos: []aovivo.JogoVivo{j("0", 3)}})
	g.GuardarDia(&aovivo.Dia{Data: "2026-12-28", Jogos: []aovivo.JogoVivo{j("1", 3), j("2", 2)}})
	g.GuardarDia(&aovivo.Dia{Data: "2026-12-28", Jogos: []aovivo.JogoVivo{j("1", 3), j("2", 3)}})
	g.GuardarDia(&aovivo.Dia{Data: "2026-12-29", Jogos: []aovivo.JogoVivo{j("3", 1), j("4", 2)}})
	ps := Nova(l, motor.NovoAcervo(t.TempDir()), "outra").Placares()
	if len(ps) != 2 || ps[0].ID != "1" || ps[1].ID != "2" || ps[1].Data != "2026-12-28" || ps[1].Evento != "42" {
		t.Fatalf("%+v", ps)
	}
}
