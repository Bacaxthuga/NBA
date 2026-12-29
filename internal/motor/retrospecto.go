package motor

import (
	"path/filepath"
	"slices"

	"quadranba/internal/base"
)

// Duelo soma os jogos de duas equipes em uma temporada e fase.
type Duelo struct {
	Ano  int    `json:"ano"`
	Fase string `json:"fase"`
	VA   int    `json:"va"`
	VB   int    `json:"vb"`
	PA   int    `json:"pa"`
	PB   int    `json:"pb"`
}

type Retrospecto struct {
	Duelos []Duelo    `json:"duelos"` // da temporada mais nova para a mais antiga
	MaiorA *base.Jogo `json:"maiorA"` // vitória mais folgada de cada lado
	MaiorB *base.Jogo `json:"maiorB"`
	Desde  int        `json:"desde"`
	Falta  bool       `json:"falta"` // há temporadas sem os jogos neste aparelho
}

// Retrospecto junta todas as temporadas com jogos, até o ano e o corte dados. O código
// da equipe acompanha a franquia quando ela muda de cidade.
func (a *Acervo) Retrospecto(ea, eb int64, ate int, corte string) Retrospecto {
	r := Retrospecto{Duelos: []Duelo{}}
	anos := slices.DeleteFunc(base.ComArquivo(a.Pasta, "jogos.parquet"), func(x int) bool { return x > ate })
	if len(anos) == 0 {
		return r
	}
	r.Desde, r.Falta = anos[0], len(anos) < ate-base.PrimeiraTemporada+1
	for _, ano := range slices.Backward(anos) {
		js, err := base.Ler[base.Jogo](filepath.Join(a.Pasta, itoa(ano), "jogos.parquet"))
		if err != nil {
			continue
		}
		var v []Duelo
		for i := range js {
			j := &js[i]
			if !j.Final || !(j.Casa == ea && j.Fora == eb || j.Casa == eb && j.Fora == ea) || corte != "" && j.Data > corte {
				continue
			}
			k := slices.IndexFunc(v, func(d Duelo) bool { return d.Fase == j.Fase })
			if k < 0 {
				k, v = len(v), append(v, Duelo{Ano: ano, Fase: j.Fase})
			}
			pa, pb := int(j.PC), int(j.PF)
			if j.Fora == ea {
				pa, pb = pb, pa
			}
			v[k].PA += pa
			v[k].PB += pb
			m := &r.MaiorA
			if pa > pb {
				v[k].VA++
			} else {
				v[k].VB++
				m = &r.MaiorB
			}
			if *m == nil || abs(int((*m).PC-(*m).PF)) < abs(pa-pb) {
				c := *j
				*m = &c
			}
		}
		slices.Reverse(v) // playoffs antes da temporada regular, como o resto da lista
		r.Duelos = append(r.Duelos, v...)
	}
	return r
}
