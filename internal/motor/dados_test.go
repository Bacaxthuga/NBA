package motor

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"quadranba/internal/base"
)

// Estes testes usam a base real. A pasta vem de QUADRA_DADOS ou de ../../Dados.
func acervo(t *testing.T, anos ...int) *Acervo {
	p := os.Getenv("QUADRA_DADOS")
	if p == "" {
		p = filepath.Join("..", "..", "Dados")
	}
	a := NovoAcervo(p)
	for _, x := range anos {
		if _, err := a.Abrir(x); err != nil {
			t.Skipf("temporada %d não instalada: %v", x, err)
		}
	}
	return a
}

func TestVinculosNaData(t *testing.T) {
	a := acervo(t, 2024, 2026)
	s, _ := a.Abrir(2026)
	for _, p := range s.Cad { // nomes vêm da base; aqui só se confere o resultado
		switch p.Nome {
		case "Nikola Jokić", "Christian Braun", "Jamal Murray":
			if v := s.Eq[s.VinculoEm(p.PID, "2026-12-17")]; v == nil || v.Sigla != "DEN" {
				t.Errorf("%s em %v", p.Nome, v)
			}
		}
	}
	s, _ = a.Abrir(2024)
	trocados := 0
	for pid, as := range s.AtuPID {
		pri, ult := as[0], as[len(as)-1]
		if pri.Time == ult.Time {
			continue
		}
		trocados++
		if v := s.VinculoEm(pid, s.JogoIdx[pri.Jogo].Data); v != pri.Time {
			t.Fatalf("%s: vínculo inicial %d, esperado %d", s.NomeDe(pid), v, pri.Time)
		}
		if v := s.VinculoEm(pid, ""); v != ult.Time {
			t.Fatalf("%s: vínculo final %d, esperado %d", s.NomeDe(pid), v, ult.Time)
		}
	}
	if trocados < 40 {
		t.Errorf("só %d atletas trocados em 2024–25", trocados)
	}
}

func TestQuatroCasosSomamOJogo(t *testing.T) {
	s, _ := acervo(t, 2025).Abrir(2025)
	r := Recorte{Fase: "RS"}
	for tm := range s.Eq {
		fs, err := s.Formacoes(tm, 2, r, 100, 0, false)
		if err != nil || len(fs) == 0 {
			t.Fatal(err)
		}
		x, y := fs[0].PIDs[0], fs[0].PIDs[1]
		q, n, err := s.QuatroCasos(tm, x, y, r)
		if err != nil || n == 0 || len(q) != 4 {
			t.Fatal(err, n)
		}
		soma, min := 0, 0.
		for _, c := range q {
			soma += c.Posses
			if v, ok := c.Min.(float64); ok {
				min += v
			}
		}
		com := 0
		for id := range s.JogoIdx {
			tem := 0
			for _, a := range s.AtuJogo[id] {
				if a.Time == tm && a.Jogou() && (a.PID == x || a.PID == y) {
					tem++
				}
			}
			if tem == 2 && s.JogoIdx[id].Fase == "RS" {
				for _, p := range s.PossesDoJogo(id) {
					if p.Vale {
						com++
					}
				}
			}
		}
		if soma != com {
			t.Errorf("equipe %d: as quatro situações somam %d posses, os jogos têm %d", tm, soma, com)
		}
		if m := min / float64(n); m < 47 || m > 51 {
			t.Errorf("equipe %d: %.1f minutos por jogo nas quatro situações", tm, m)
		}
	}
}

func TestProrrogacaoETrechos(t *testing.T) {
	s, _ := acervo(t, 2025).Abrir(2025)
	n := 0
	for i := range s.Jogos {
		j := &s.Jogos[i]
		if !j.Final || j.Pror == 0 {
			continue
		}
		n++
		seg := map[int64]int32{}
		for _, a := range s.AtuJogo[j.ID] {
			seg[a.Time] += a.Seg
		}
		for tm, v := range seg { // 240 minutos mais 25 por prorrogação
			if e := int32(5 * (2880 + 300*j.Pror)); v < e-60 || v > e+60 {
				t.Errorf("%s, equipe %d: %d s, esperado %d", j.ID, tm, v, e)
			}
		}
		tr := s.Trechos(j.ID)
		if len(tr) == 0 || int(tr[len(tr)-1].Per) != 4+int(j.Pror) {
			t.Errorf("%s: trechos não chegam à prorrogação", j.ID)
			continue
		}
		var pc, pf int32
		for k, x := range tr {
			pc, pf = pc+x.PC, pf+x.PF
			if x.Fim > x.Ini || (k > 0 && x.Per == tr[k-1].Per && x.Ini > tr[k-1].Ini) { // relógio regressivo
				t.Errorf("%s: trecho fora de ordem", j.ID)
			}
		}
		if pc != j.PC || pf != j.PF {
			t.Errorf("%s: trechos somam %d–%d, placar %d–%d", j.ID, pc, pf, j.PC, j.PF)
		}
	}
	if n < 30 {
		t.Errorf("só %d jogos com prorrogação", n)
	}
}

func TestContinuidadeDasFormacoes(t *testing.T) {
	s, _ := acervo(t, 2025).Abrir(2025)
	ps, err := s.Posses()
	if err != nil {
		t.Fatal(err)
	}
	ruim, tot := 0, 0
	for i := range ps {
		p := &ps[i]
		for _, v := range [][5]int64{p.Ataque(), p.Defesa()} {
			tot++
			m := map[int64]bool{}
			for _, x := range v {
				m[x] = true
			}
			if len(m) != 5 || m[0] {
				ruim++
			}
		}
	}
	if float64(ruim) > .005*float64(tot) {
		t.Errorf("%d de %d formações sem cinco atletas distintos", ruim, tot)
	}
	t.Logf("%d de %d formações incompletas", ruim, tot)
}

func TestSomaDoBoxScore(t *testing.T) {
	for _, ano := range []int{1998, 2011, 2025} {
		a := acervo(t, ano)
		s, _ := a.Abrir(ano)
		difere := 0
		for i := range s.Jogos {
			j := &s.Jogos[i]
			if !j.Final {
				continue
			}
			p := map[int64]int32{}
			for _, x := range s.AtuJogo[j.ID] {
				p[x.Time] += x.PTS
				if x.PTS != 2*x.FGM+x.FG3M+x.FTM {
					t.Errorf("%s: pontos de %s não fecham", j.ID, x.Nome)
				}
			}
			if p[j.Casa] != j.PC || p[j.Fora] != j.PF {
				difere++
				t.Logf("divergência na fonte, %s: box %d–%d, placar %d–%d", j.ID, p[j.Casa], p[j.Fora], j.PC, j.PF)
			}
		}
		if difere > 1 {
			t.Errorf("%d: %d jogos com box diferente do placar", ano, difere)
		}
	}
}

func TestHistoricoSemFuturo(t *testing.T) {
	a := acervo(t, 2025)
	s, _ := a.Abrir(2025)
	corte := "2026-01-10"
	r := Recorte{Fase: "RS", Corte: corte}
	antes := s.Linhas(r)
	for p := range antes {
		for _, x := range s.Atuacoes(p, r) {
			if s.JogoIdx[x.Jogo].Data > corte {
				t.Fatal("atuação posterior ao corte")
			}
		}
	}
	// Um futuro diferente não pode mudar a previsão nem as forças.
	var id string
	for i := range s.Jogos {
		if s.Jogos[i].Data == corte {
			id = s.Jogos[i].ID
			break
		}
	}
	p1, err := a.Prever(s, id, nil)
	if err != nil {
		t.Fatal(err)
	}
	if p1.Boletim > InicioLeste(s.JogoIdx[id]) {
		t.Errorf("boletim %s posterior ao jogo", p1.Boletim)
	}
	b := acervo(t)
	u, _ := b.Abrir(2025)
	for i := range u.Jogos {
		if u.Jogos[i].Data >= corte && u.Jogos[i].Final {
			u.Jogos[i].PC, u.Jogos[i].PF = 200, 50
		}
	}
	for i := range u.Atu {
		if u.JogoIdx[u.Atu[i].Jogo].Data >= corte {
			u.Atu[i].PTS, u.Atu[i].Seg = 99, 100
		}
	}
	p2, err := b.Prever(u, id, nil)
	if err != nil {
		t.Fatal(err)
	}
	if p1.Chance != p2.Chance || p1.PtsCasa != p2.PtsCasa || p1.Casa[0].Media["pts"] != p2.Casa[0].Media["pts"] {
		t.Errorf("a previsão usou o futuro: %v e %v", p1.Chance, p2.Chance)
	}
}

func TestAusenciaETitulares(t *testing.T) {
	a := acervo(t, 2025)
	s, _ := a.Abrir(2025)
	var id string
	for i := range s.Jogos {
		if s.Jogos[i].Data == "2026-01-10" {
			id = s.Jogos[i].ID
			break
		}
	}
	p, _ := a.Prever(s, id, nil)
	tit := func(v []ProjJogador) (n int, min float64, m map[int64]ProjJogador) {
		m = map[int64]ProjJogador{}
		for _, x := range v {
			m[x.PID] = x
			if x.Titular {
				n++
			}
			min += x.Min.(float64)
		}
		return
	}
	n, min, m := tit(p.Casa)
	if n != 5 || math.Abs(min-240) > .5 {
		t.Errorf("titulares %d, minutos %.1f", n, min)
	}
	var melhor ProjJogador
	for _, x := range m {
		if x.Titular && (melhor.PID == 0 || x.Min.(float64) > melhor.Min.(float64)) {
			melhor = x
		}
	}
	q, err := a.Prever(s, id, map[int64]int{melhor.PID: 0}) // ausência confirmada
	if err != nil {
		t.Fatal(err)
	}
	n, min, m = tit(q.Casa)
	if n != 5 || math.Abs(min-240) > .5 {
		t.Errorf("depois da ausência: titulares %d, minutos %.1f", n, min)
	}
	if x, ok := m[melhor.PID]; ok && (x.Min.(float64) != 0 || x.Titular) {
		t.Errorf("%s segue com minutos após a ausência", melhor.Nome)
	}
	if q.PtsCasa == p.PtsCasa {
		t.Error("a ausência não mudou a projeção")
	}
}

func TestBoletimDesatualizado(t *testing.T) {
	s, _ := acervo(t, 2025).Abrir(2025)
	datas := map[string]bool{}
	for _, l := range s.Les {
		datas[l.Data] = true
	}
	d := "2026-01-10"
	for _, l := range s.BoletimEm(d, d+" 23:59:59") {
		if l.Data > d {
			t.Fatal("boletim do futuro")
		}
	}
	for _, x := range s.Situacoes("2026-01-10") {
		if x.Data > "2026-01-10" {
			t.Fatal("situação do futuro")
		}
	}
	if len(datas) < 100 {
		t.Errorf("boletins em só %d dias", len(datas))
	}
}

func TestRotacao240(t *testing.T) {
	s, _ := acervo(t, 2025).Abrir(2025)
	for tm := range s.Eq {
		r, err := s.MontarRotacao(PedidoRot{Time: tm, Objetivo: "equilibrio"}, Recorte{Fase: "RS"})
		if err != nil {
			t.Fatal(err)
		}
		tot := 0
		for _, x := range r.Atletas {
			tot += x.Min
		}
		if tot != 240 {
			t.Errorf("equipe %d: %d minutos", tm, tot)
		}
		if len(r.Atletas) > 10 {
			t.Errorf("equipe %d: %d atletas na rotação", tm, len(r.Atletas))
		}
		for i, n := range r.Notas { // sem quinteto muito abaixo dos outros, e o mais forte no fim
			if d := f64(n) - f64(r.Media); d < -6 || i >= 14 && d < 0 {
				t.Errorf("equipe %d, bloco %d: nota %v para média %v", tm, i, n, r.Media)
			}
		}
		for i, b := range r.Blocos {
			m := map[int64]bool{}
			for _, p := range b {
				m[p] = true
			}
			if len(m) != 5 {
				t.Errorf("equipe %d, bloco %d: %d atletas", tm, i, len(m))
			}
		}
		// Quem fecha o jogo e os limites continuam valendo depois da arrumação dos blocos.
		f, l := r.Atletas[len(r.Atletas)-1].PID, r.Atletas[0].PID
		r, err = s.MontarRotacao(PedidoRot{Time: tm, Objetivo: "defesa", Fecham: []int64{f}, Limites: map[int64]int{l: 12}, Tamanho: 8}, Recorte{Fase: "RS"})
		if err != nil {
			t.Fatal(err)
		}
		for _, x := range r.Atletas {
			if x.PID == f && !(x.Blocos[14] && x.Blocos[15]) || x.PID == l && x.Min > 12 {
				t.Errorf("equipe %d: restrição desfeita em %+v", tm, x)
			}
		}
	}
}

func TestPremiadosAtuaramNaTemporada(t *testing.T) {
	a := acervo(t, 2024)
	s, _ := a.Abrir(2024)
	for _, c := range a.Premios(s, Recorte{Fase: "RS"}) {
		for _, x := range c.Lista {
			if pid := x["pid"].(int64); len(s.AtuPID[pid]) == 0 {
				t.Errorf("%s: %d não atuou", c.Premio, pid)
			}
		}
	}
}

func TestClassificacao(t *testing.T) {
	s, _ := acervo(t, 2024).Abrir(2024)
	v, d := 0, 0
	for _, l := range s.Classificacao("") {
		v, d = v+l.V, d+l.D
		if l.V+l.D != 82 {
			t.Errorf("equipe %d com %d jogos", l.Time, l.V+l.D)
		}
	}
	if v != 1230 || d != 1230 {
		t.Errorf("%d vitórias e %d derrotas", v, d)
	}
}

var _ = base.Regular

func TestModeloDeElenco(t *testing.T) {
	if len(pesos.X) != len(NomesAtrib) || pesos.Sigma < 10 || pesos.Sigma > 16 {
		t.Fatal("pesos fora do formato: rode tools/pesos.py")
	}
	a := acervo(t, 2025)
	s, _ := a.Abrir(2025)
	var j *base.Jogo
	for i := range s.Jogos {
		if s.Jogos[i].Data == "2026-01-10" {
			j = &s.Jogos[i]
			break
		}
	}
	p, err := a.Prever(s, j.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	var m ProjJogador
	for _, x := range p.Casa {
		if x.Valor != nil && x.Min.(float64) > 25 && (m.PID == 0 || x.Valor.(float64) > m.Valor.(float64)) {
			m = x
		}
	}
	com, _ := a.Prever(s, j.ID, map[int64]int{m.PID: 1})
	sem, _ := a.Prever(s, j.ID, map[int64]int{m.PID: 0})
	if com.Chance.(float64) <= sem.Chance.(float64) {
		t.Errorf("sem %s a chance foi de %v para %v", m.Nome, com.Chance, sem.Chance)
	}
	if d := (p.PtsCasa.(float64) - p.PtsFora.(float64)) / pesos.Sigma; (d > 0) != (p.Chance.(float64) > 50) {
		t.Error("placar e chance discordam")
	}
}

func TestAvancado(t *testing.T) {
	s, _ := acervo(t, 2025).Abrir(2025)
	av := s.Avancado()
	if len(av.Jogadas) < 3000 || len(av.Rastreio) < 400 || len(av.Esforco) < 20000 {
		t.Fatalf("jogadas %d, rastreio %d, esforço %d", len(av.Jogadas), len(av.Rastreio), len(av.Esforco))
	}
	corte := "2026-02-01"
	for _, x := range s.TransacoesAte(corte, 0, 0) {
		if x.Data > corte {
			t.Fatal("movimentação posterior ao corte")
		}
	}
}
