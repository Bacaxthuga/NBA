package motor

import (
	"sort"
	"strings"

	"quadranba/internal/base"
)

// Duração das ausências: cada caso vai do primeiro boletim com "Out" até a
// atuação seguinte. Quem ainda não voltou conta como caso em aberto, para a
// mediana não ficar curta demais por só enxergar quem já voltou.

type caso struct {
	ini, fim string // fim: volta à quadra ou, no caso em aberto, último boletim
	regiao   string
	grau     int
	voltou   bool
}

type curva struct {
	n       int
	mediana float64
	acima   bool // menos da metade voltou dentro do período observado
}

type ausencias struct {
	atual map[int64]caso
	curva map[string]curva
}

// Motivos que não são problema físico nem afastamento: não têm casos parecidos.
var semPrazo = map[string]bool{"": true, "G League": true, "Troca pendente": true, "Decisão técnica": true, "Inelegível": true, "Suspensão": true, "Fora do time": true}

var graus = []string{"", "entorse ou distensão", "cirurgia, fratura ou ruptura"}

func grauLesao(m string) int {
	x := strings.ToLower(m)
	for _, k := range []string{"surg", "repair", "reconstr", "tear", "torn", "ruptur", "fractur", "broken", "avuls", "arthroscop", "dislocat"} {
		if strings.Contains(x, k) {
			return 2
		}
	}
	if strings.Contains(x, "sprain") || strings.Contains(x, "strain") {
		return 1
	}
	return 0
}

func (t *Temporada) ausencias(ref string) *ausencias {
	return memo(t, "ausencias"+ref, func() *ausencias {
		foras := map[int64][]base.Lesao{}
		for _, l := range t.Les { // ordenado por data
			if l.Data <= ref && l.Status == "Out" {
				foras[l.PID] = append(foras[l.PID], l)
			}
		}
		r := &ausencias{atual: map[int64]caso{}, curva: map[string]curva{}}
		var casos []caso
		for pid, ls := range foras {
			var jogou []string
			for _, a := range t.AtuPID[pid] {
				if d := t.JogoIdx[a.Jogo].Data; a.Jogou() && d <= ref {
					jogou = append(jogou, d)
				}
			}
			sort.Strings(jogou)
			var c *caso
			fecha := func() {
				if c != nil && c.regiao != "" {
					casos = append(casos, *c)
				}
				c = nil
			}
			for _, l := range ls {
				if c != nil {
					if i := sort.SearchStrings(jogou, c.fim+"~"); i < len(jogou) && jogou[i] < l.Data {
						c.fim, c.voltou = jogou[i], true
						fecha()
					} else if Dias(c.fim, l.Data) > 60 {
						fecha()
					}
				}
				reg := regiaoLesao(l.Motivo)
				if c == nil {
					if semPrazo[reg] {
						continue
					}
					c = &caso{ini: l.Data}
				}
				c.fim = l.Data
				if !semPrazo[reg] {
					c.regiao, c.grau = reg, max(c.grau, grauLesao(l.Motivo))
				}
			}
			if c == nil {
				continue
			}
			if i := sort.SearchStrings(jogou, c.fim+"~"); i < len(jogou) {
				c.fim, c.voltou = jogou[i], true
			} else {
				r.atual[pid] = *c
			}
			fecha()
		}
		g := map[string][]caso{}
		for _, c := range casos {
			g[chaveCaso(c.regiao, c.grau)] = append(g[chaveCaso(c.regiao, c.grau)], c)
			if c.grau > 0 {
				g[chaveCaso("", c.grau)] = append(g[chaveCaso("", c.grau)], c)
			}
		}
		for k, v := range g {
			r.curva[k] = medianaFora(v)
		}
		return r
	})
}

func chaveCaso(regiao string, grau int) string { return regiao + "|" + graus[grau] }

// medianaFora usa Kaplan-Meier: o caso em aberto sai da conta no dia em que
// deixou de ser observado, sem ser tratado como volta.
func medianaFora(v []caso) curva {
	sort.Slice(v, func(a, b int) bool {
		x, y := Dias(v[a].ini, v[a].fim), Dias(v[b].ini, v[b].fim)
		return x < y || x == y && v[a].voltou && !v[b].voltou
	})
	s, risco, c := 1.0, float64(len(v)), curva{n: len(v), acima: true}
	for _, x := range v {
		d := float64(Dias(x.ini, x.fim))
		if x.voltou {
			s *= 1 - 1/risco
		}
		risco--
		if c.mediana = d; s <= .5+1e-9 {
			c.acima = false
			return c
		}
	}
	return c
}

// parecidos procura a mesma região com a mesma gravidade e, sem dez casos, a
// mesma gravidade em qualquer região.
func (r *ausencias) parecidos(regiao string, grau int) (dias any, acima bool, n int, grupo string) {
	if semPrazo[regiao] {
		return nil, false, 0, ""
	}
	c, grupo := r.curva[chaveCaso(regiao, grau)], regiao
	if c.n < 10 && grau > 0 {
		c, grupo = r.curva[chaveCaso("", grau)], "Qualquer região"
	}
	if c.n < 10 {
		return nil, false, c.n, ""
	}
	if grau > 0 {
		grupo += ", " + graus[grau]
	}
	return c.mediana, c.acima, c.n, grupo
}
