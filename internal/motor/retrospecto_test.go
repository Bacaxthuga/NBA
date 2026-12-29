package motor

import (
	"testing"

	"quadranba/internal/base"
)

func TestRetrospecto(t *testing.T) {
	a := acervo(t, 1996, 2007, 2009, 2025)
	const lal, bos, okc, uta = 1610612747, 1610612738, 1610612760, 1610612762
	r := a.Retrospecto(lal, bos, 2026, "")
	if r.Desde != base.PrimeiraTemporada || r.Falta {
		t.Fatalf("cobertura: %+v", r)
	}
	pa, pb := 0, 0 // finais de 2008 (4–2 Boston) e 2010 (4–3 Los Angeles)
	for _, d := range r.Duelos {
		if d.Fase == base.Playoff {
			pa, pb = pa+d.VA, pb+d.VB
		}
	}
	if pa != 6 || pb != 7 {
		t.Errorf("playoffs %d a %d", pa, pb)
	}
	inv := a.Retrospecto(bos, lal, 2026, "")
	for i, d := range r.Duelos {
		if e := inv.Duelos[i]; e.VA != d.VB || e.PA != d.PB || e.Ano != d.Ano {
			t.Fatalf("invertido: %+v e %+v", d, e)
		}
	}
	if *r.MaiorA != *inv.MaiorB || r.MaiorB.ID == r.MaiorA.ID {
		t.Error("maiores vitórias não batem ao inverter")
	}
	if r = a.Retrospecto(lal, bos, 2026, "2008-06-10"); r.Duelos[0].Ano != 2007 || r.Duelos[0].VA+r.Duelos[0].VB != 3 {
		t.Errorf("corte no meio da final de 2008: %+v", r.Duelos[0])
	}
	// Seattle leva o histórico para Oklahoma City.
	if r = a.Retrospecto(okc, uta, 2000, ""); len(r.Duelos) == 0 || r.Duelos[len(r.Duelos)-1].Ano != 1996 {
		t.Errorf("Seattle × Utah: %+v", r.Duelos)
	}
}
