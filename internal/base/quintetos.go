package base

import "sort"

// Procedência do quinteto em cada posse.
const (
	FontRotacao   = "rotation"   // entradas e saídas publicadas pela NBA
	FontConferida = "conferida"  // reconstruído pelos lances e aprovado pelos minutos oficiais
	FontCorrigida = "corrigida"  // idem, com troca de atleta feita por este conversor
	FontDuvida    = "divergente" // os minutos do jogo não fecham com o box score
)

// conferirQuintetos compara, jogo a jogo, os segundos de cada atleta em quadra
// com os minutos oficiais. Onde a diferença passa da tolerância, procura no
// mesmo período um atleta com sobra e um colega com falta equivalente e troca um
// pelo outro no trecho, desde que nenhum lance mostre o contrário. Devolve
// quantos jogos foram corrigidos e quantos seguem divergentes.
func conferirQuintetos(pos []Posse, atu []Atuacao, lances []Lance) (corrigidos, duvida int) {
	porA := map[string][]*Atuacao{}
	for i := range atu {
		porA[atu[i].Jogo] = append(porA[atu[i].Jogo], &atu[i])
	}
	porL := map[string][]Lance{}
	for i := 0; i < len(lances); {
		f := i
		for f < len(lances) && lances[f].Jogo == lances[i].Jogo {
			f++
		}
		porL[lances[i].Jogo] = lances[i:f]
		i = f
	}
	for i := 0; i < len(pos); {
		f := i
		for f < len(pos) && pos[f].Jogo == pos[i].Jogo {
			f++
		}
		n, bom := conferirJogo(pos[i:f], porA[pos[i].Jogo], porL[pos[i].Jogo])
		if n > 0 {
			corrigidos++
		}
		if !bom {
			duvida++
		}
		i = f
	}
	return
}

// tolerancia em segundos: um minuto, ou dois quando a fonte arredondou o box
// score para minutos inteiros.
func tolerancia(as []*Atuacao) int32 {
	for _, a := range as {
		if a.Seg%60 != 0 {
			return 60
		}
	}
	return 120
}

func (p *Posse) lado(time int64) []*int64 {
	switch time {
	case p.Atk:
		return []*int64{&p.O1, &p.O2, &p.O3, &p.O4, &p.O5}
	case p.Def:
		return []*int64{&p.D1, &p.D2, &p.D3, &p.D4, &p.D5}
	}
	return nil
}

func (p *Posse) tem(time, pid int64) bool {
	for _, x := range p.lado(time) {
		if *x == pid {
			return true
		}
	}
	return false
}

func conferirJogo(ps []Posse, as []*Atuacao, ls []Lance) (trocas int, bom bool) {
	tol := tolerancia(as)
	falta := map[int64]int32{} // minutos oficiais menos minutos em quadra
	time := map[int64]int64{}
	for _, a := range as {
		falta[a.PID] += a.Seg
		time[a.PID] = a.Time
	}
	for i := range ps {
		p := &ps[i]
		for _, tm := range []int64{p.Atk, p.Def} {
			for _, x := range p.lado(tm) {
				falta[*x] -= p.Ini - p.Fim
				if time[*x] == 0 {
					time[*x] = tm
				}
			}
		}
	}
	ruins := func() []int64 {
		var v []int64
		for pid, d := range falta {
			if d > tol || d < -tol {
				v = append(v, pid)
			}
		}
		sort.Slice(v, func(a, b int) bool { return v[a] < v[b] })
		return v
	}
	aprova := func(corr bool) {
		q := FontConferida
		if corr {
			q = FontCorrigida
		}
		if len(ruins()) > 0 {
			q = FontDuvida
		}
		for i := range ps {
			if ps[i].Font != FontRotacao || corr || q == FontDuvida {
				ps[i].Font = q
			}
		}
	}
	if len(ruins()) == 0 {
		aprova(false)
		return 0, true
	}
	// agiu conta os lances do atleta dentro do intervalo aberto.
	agiu := func(pid int64, per, de, ate int32) (n int32) {
		for i := range ls {
			l := &ls[i]
			if l.PID == pid && l.Per == per && l.Rel < de-1 && l.Rel > ate+1 && l.Tipo != "substitution" && l.Tipo != "foul" && l.Tipo != "other" && l.Tipo != "timeout" {
				n++
			}
		}
		return n
	}
	abs := func(x int32) int32 { return max(x, -x) }
	for range 12 {
		type mov struct {
			de, ate         int
			sai, ent        int64
			seg, gana, prov int32
		}
		var ms []mov
		rs := ruins()
		for _, s := range rs {
			if falta[s] >= 0 {
				continue
			}
			for _, e := range rs {
				if falta[e] <= 0 || time[e] != time[s] {
					continue
				}
				tm := time[s]
				for i := 0; i < len(ps); {
					// trecho contínuo, no mesmo período, com s em quadra e e fora
					f := i
					for f < len(ps) && ps[f].Per == ps[i].Per && ps[f].tem(tm, s) && !ps[f].tem(tm, e) {
						f++
					}
					if f == i {
						i++
						continue
					}
					seg := ps[i].Ini - ps[f-1].Fim
					g := abs(falta[s]) + abs(falta[e]) - abs(falta[s]+seg) - abs(falta[e]-seg)
					if g >= 45 && g >= seg && agiu(s, ps[i].Per, ps[i].Ini, ps[f-1].Fim) == 0 {
						ms = append(ms, mov{i, f, s, e, seg, g, agiu(e, ps[i].Per, ps[i].Ini, ps[f-1].Fim)})
					}
					i = f
				}
			}
		}
		if len(ms) == 0 {
			break
		}
		// Vale o trecho em que o reserva aparece nos lances. Sem essa prova, só um
		// trecho que feche os minutos sozinho, sem outro candidato parecido.
		sort.SliceStable(ms, func(a, b int) bool {
			if (ms[a].prov > 0) != (ms[b].prov > 0) {
				return ms[a].prov > 0
			}
			return ms[a].gana > ms[b].gana
		})
		m := ms[0]
		if m.prov == 0 && (len(ms) > 1 && ms[1].gana > m.gana*7/10 || abs(falta[m.sai]+m.seg) > tol) {
			break
		}
		for i := m.de; i < m.ate; i++ {
			for _, x := range ps[i].lado(time[m.sai]) {
				if *x == m.sai {
					*x = m.ent
				}
			}
		}
		falta[m.sai] += m.seg
		falta[m.ent] -= m.seg
		trocas++
	}
	aprova(trocas > 0)
	return trocas, len(ruins()) == 0
}
