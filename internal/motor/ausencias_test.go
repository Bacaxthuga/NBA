package motor

import "testing"

func TestMedianaFora(t *testing.T) {
	c := func(fim string, v bool) caso { return caso{ini: "2026-01-01", fim: fim, voltou: v} }
	if r := medianaFora([]caso{c("2026-01-03", true), c("2026-01-05", true), c("2026-01-09", true)}); r.acima || r.mediana != 4 {
		t.Error("três voltas", r)
	}
	// Dois dos quatro seguem fora: a mediana só considera quem ainda estava em risco.
	if r := medianaFora([]caso{c("2026-01-03", true), c("2026-01-04", false), c("2026-01-11", true), c("2026-02-20", false)}); r.acima || r.mediana != 10 {
		t.Error("com casos em aberto", r)
	}
	if r := medianaFora([]caso{c("2026-01-03", true), c("2026-02-20", false), c("2026-03-02", false)}); !r.acima || r.mediana != 60 {
		t.Error("menos da metade voltou", r)
	}
}

func TestGrauLesao(t *testing.T) {
	for m, g := range map[string]int{"Injury/Illness - Right ACL; Surgery": 2, "Injury/Illness - Left Ankle; Sprain": 1, "Injury/Illness - Left Knee; Soreness": 0, "Injury/Illness - Right Hamstring; Strain": 1, "Injury/Illness - Left Foot; Fracture": 2} {
		if r := grauLesao(m); r != g {
			t.Errorf("%s: %d, esperado %d", m, r, g)
		}
	}
}

// Cirurgia, fratura e ruptura tiram o atleta por muito mais tempo do que uma entorse na mesma região.
func TestAusenciasPorGravidade(t *testing.T) {
	s, _ := acervo(t, 2025).Abrir(2025)
	a := s.ausencias("2026-04-12")
	for k, v := range a.curva {
		if v.n >= 10 {
			t.Logf("%-50s %4.0f dias, acima %v, %d casos", k, v.mediana, v.acima, v.n)
		}
	}
	leve, _, _, _ := a.parecidos("Joelho", 1)
	grave, _, _, _ := a.parecidos("Joelho", 2)
	if leve == nil || grave == nil || grave.(float64) < 3*leve.(float64) {
		t.Fatal(leve, grave)
	}
	if d, _, _, _ := a.parecidos("G League", 0); d != nil {
		t.Fatal("vaga na G League não tem prazo")
	}
}
