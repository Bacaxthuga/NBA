package motor

import (
	"testing"
)

func TestRegiaoLesao(t *testing.T) {
	for m, q := range map[string]string{
		"Injury/Illness - Left Achilles Tendinitis / Tendinopathy":     "Tendão de Aquiles",
		"Injury/Illness - Right ACL; Surgery":                          "Joelho",
		"Injury/Illness - Neck; Whiplash":                              "Pescoço",
		"Injury/Illness - Left Facet; Syndrome":                        "Costas",
		"Injury/Illness - Left Plantar; Fasciitis":                     "Pé",
		"Injury/Illness - Left Great Toe; Sprain":                      "Dedo do pé",
		"Injury/Illness - Right Elbow; Ulnar Collateral Ligament Tear": "Cotovelo",
		"G League - Two-Way":                                           "G League",
		"-":                                                            "",
	} {
		if r := regiaoLesao(m); r != q {
			t.Errorf("%s: %q, esperado %q", m, r, q)
		}
	}
}

// O boletim de um dia e a página de lesões descrevem o mesmo caso do mesmo jeito.
func TestBoletimDescreveALesao(t *testing.T) {
	a := acervo(t, 2025)
	s, _ := a.Abrir(2025)
	const dia = "2026-02-05"
	b := s.BoletimDia(dia, 0)
	if len(b.Lesoes) < 30 {
		t.Fatal("poucas lesões", len(b.Lesoes))
	}
	sit := map[int64]Situacao{}
	for _, l := range s.Situacoes(dia) {
		sit[l.PID] = l
	}
	com, tip := 0, 0
	for _, l := range b.Lesoes {
		if l.Data != dia {
			t.Fatal("boletim de outro dia", l)
		}
		if l.Regiao != "" {
			com++
		}
		if l.Tipico != nil {
			tip++
		}
		if x, ok := sit[l.PID]; ok && x.Em == l.Em && x != l {
			t.Fatalf("diferente da página de lesões: %+v e %+v", l, x)
		}
	}
	if com < len(b.Lesoes)*8/10 || tip == 0 {
		t.Fatalf("%d de %d com região, %d com casos parecidos", com, len(b.Lesoes), tip)
	}
}
