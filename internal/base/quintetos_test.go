package base

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

// Troca atletas em trechos de jogos com rotação oficial e mede quanto do
// quinteto verdadeiro o conferidor recupera só com minutos e lances.
func TestCorrigeQuintetosTrocados(t *testing.T) {
	d := os.Getenv("QUADRA_DADOS")
	if d == "" {
		t.Skip("defina QUADRA_DADOS")
	}
	d = filepath.Join(d, "2024")
	pos, err := Ler[Posse](filepath.Join(d, "posses.parquet"))
	if err != nil {
		t.Skip(err)
	}
	atu, _ := Ler[Atuacao](filepath.Join(d, "atuacoes.parquet"))
	lan, _ := Ler[Lance](filepath.Join(d, "lances.parquet"))
	porA, porL := map[string][]*Atuacao{}, map[string][]Lance{}
	for i := range atu {
		porA[atu[i].Jogo] = append(porA[atu[i].Jogo], &atu[i])
	}
	for _, l := range lan {
		porL[l.Jogo] = append(porL[l.Jogo], l)
	}
	r := rand.New(rand.NewPCG(1, 2))
	casos, certos, piores, igual := 0, 0, 0, 0
	for i := 0; i < len(pos) && casos < 400; {
		f := i
		for f < len(pos) && pos[f].Jogo == pos[i].Jogo {
			f++
		}
		jogo, id := append([]Posse{}, pos[i:f]...), pos[i].Jogo
		i = f
		if n, bom := conferirJogo(append([]Posse{}, jogo...), porA[id], porL[id]); !bom || n > 0 {
			continue
		}
		k := r.IntN(len(jogo))
		for k > 0 && jogo[k-1].Per == jogo[k].Per {
			k--
		}
		tm, sai := jogo[k].Atk, jogo[k].O1
		var ent int64
		for _, a := range porA[id] {
			if a.Time == tm && a.Jogou() && !jogo[k].tem(tm, a.PID) {
				ent = a.PID
				break
			}
		}
		err := append([]Posse{}, jogo...)
		seg := int32(0)
		for e := k; e < len(err) && err[e].Per == err[k].Per && err[e].tem(tm, sai) && !err[e].tem(tm, ent); e++ {
			for _, x := range err[e].lado(tm) {
				if *x == sai {
					*x = ent
				}
			}
			seg += err[e].Ini - err[e].Fim
		}
		if seg < 120 || ent == 0 {
			continue
		}
		casos++
		dif := func(v []Posse) (n int) {
			for q := range v {
				for _, x := range jogo[q].lado(tm) {
					if !v[q].tem(tm, *x) {
						n++
					}
				}
			}
			return
		}
		antes := dif(err)
		conferirJogo(err, porA[id], porL[id])
		switch dep := dif(err); {
		case dep == 0:
			certos++
		case dep > antes:
			piores++
		case dep == antes:
			igual++
		}
	}
	t.Logf("%d trocas de teste: %d recuperadas por inteiro, %d sem mudança, %d pioraram", casos, certos, igual, piores)
	if casos < 200 || float64(certos) < .6*float64(casos) || piores > casos/20 {
		t.Fatal("recuperação abaixo do esperado")
	}
}
