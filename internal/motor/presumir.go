package motor

import (
	"math"
	"strings"

	"quadranba/internal/base"
)

// Enquanto o boletim do jogo não sai, a última notícia de cada atleta diz mais
// do que nada: quem estava fora no jogo anterior costuma seguir fora.

type presumida struct {
	chance float64
	status string
}

// chanceVolta é a parte dos atletas que atuou no jogo seguinte da equipe, por
// motivo publicado e por jogos perdidos em sequência (1, 2, 3, 4 a 8, 9 a 25 e
// mais). Medida em 2021–22 a 2025–26, com 54 mil casos.
var chanceVolta = map[string][6]float64{
	"descanso": {.85, .32, .17, .10, .09, .02},
	"doença":   {.54, .47, .40, .23, .09, .02},
	"outra":    {.45, .27, .22, .18, .06, .02},
	"entorse":  {.29, .19, .17, .13, .09, .04},
	"cirurgia": {.17, .04, .02, .02, .02, .01},
	"afastado": {.23, .15, .15, .10, .03, .01},
	"gleague":  {.20, .14, .12, .10, .07, .03},
	"liberado": {.48, .43, .40, .39, .33, .20}, // no boletim, mas não como fora
	"semaviso": {.46, .39, .34, .22, .06, .01},
}

// seguir marca quem atuou no último jogo: a chance depende dos minutos médios.
const seguir = -1

// chanceSeguir foi medida nas mesmas temporadas, com 138 mil casos: reservas de
// poucos minutos ficam fora por opção do técnico bem mais do que os titulares.
func chanceSeguir(min float64) float64 {
	switch {
	case min < 5:
		return .42
	case min < 10:
		return .60
	case min < 15:
		return .79
	case min < 20:
		return .89
	}
	return .93
}

// chanceForaDaLista vale quando o boletim do jogo já saiu e não cita o atleta: por
// jogos perdidos em sequência (0, 1, 2, 3 a 8 e mais) e por minutos médios (até
// 5, 10, 15, 20 e mais). Medida em 2021–22 a 2025–26, com 171 mil casos.
var chanceForaDaLista = [5][5]float64{
	{.45, .63, .83, .94, .995}, {.41, .47, .53, .61, .90}, {.35, .44, .46, .44, .78}, {.25, .30, .29, .32, .55}, {.06, .06, .05, .06, .13},
}

func foraDaLista(g int, min float64) float64 {
	i := 4
	if g < 3 {
		i = g
	} else if g <= 8 {
		i = 3
	}
	return chanceForaDaLista[i][int(math.Min(4, min/5))]
}

func motivoVolta(l base.Lesao) string {
	r := regiaoLesao(l.Motivo)
	switch {
	case r == "G League":
		return "gleague"
	case l.Status != "Out":
		return "liberado"
	case r == "Suspensão" || r == "Decisão técnica" || r == "Inelegível" || r == "Troca pendente" || r == "Fora do time":
		return "afastado"
	case grauLesao(l.Motivo) == 2:
		return "cirurgia"
	case r == "Descanso" || strings.Contains(strings.ToLower(l.Motivo), "management"):
		return "descanso"
	case r == "Doença" || r == "Motivo pessoal":
		return "doença"
	case grauLesao(l.Motivo) == 1:
		return "entorse"
	}
	return "outra"
}

func faixaPerdidos(g int) int {
	switch {
	case g <= 3:
		return max(g, 1) - 1
	case g <= 8:
		return 3
	case g <= 25:
		return 4
	}
	return 5
}

// presumir estima a chance de cada atleta da equipe atuar em j quando o boletim
// dele ainda não traz a equipe. Usa só o que se sabia antes de lim.
func (t *Temporada) presumir(time int64, j *base.Jogo, lim string, bol map[int64]base.Lesao) map[int64]presumida {
	if len(t.Les) == 0 || j.Final && len(bol) > 0 {
		return nil
	}
	for _, l := range bol {
		if l.Time == time {
			return nil
		}
	}
	ult, nota := "", map[int64]base.Lesao{}
	for _, l := range t.Les {
		if l.Time != time || l.Data >= lim || l.Data < Somar(lim, -12) {
			continue
		}
		if l.Data > ult {
			ult, nota = l.Data, map[int64]base.Lesao{}
		}
		nota[l.PID] = l
	}
	if ult == "" {
		return nil
	}
	var ids []string // jogos terminados da equipe, do mais recente para trás
	ate := 0         // jogos da equipe até j, contando ele
	for i := len(t.Jogos) - 1; i >= 0; i-- {
		x := &t.Jogos[i]
		if x.Casa != time && x.Fora != time {
			continue
		}
		if x.Data >= lim || !x.Final {
			if x.Data <= j.Data {
				ate++
			}
		} else if len(ids) < 30 {
			ids = append(ids, x.ID)
		}
	}
	r := map[int64]presumida{}
	perdeu := map[int64]int{}
	for g, id := range ids {
		for _, a := range t.AtuJogo[id] {
			if _, ok := perdeu[a.PID]; !ok && a.Time == time && a.Jogou() {
				perdeu[a.PID] = g
			}
		}
	}
	for pid := range nota {
		if _, ok := perdeu[pid]; !ok {
			perdeu[pid] = len(ids)
		}
	}
	for pid, g := range perdeu {
		if tm, _ := t.ultimoTime(pid, lim); tm != time {
			continue
		}
		l, listado := nota[pid]
		m, st := "semaviso", "Não atuou no último jogo"
		if listado {
			m = motivoVolta(l)
			if l.Status == "Out" {
				st = "Fora no último boletim"
			}
		}
		if listado && l.Status == "Out" && g == 0 && len(ids) > 0 && ult > t.JogoIdx[ids[0]].Data {
			g = 1 // o boletim é mais novo do que o último placar coletado
		}
		if g == 0 {
			r[pid] = presumida{seguir, "Atuou no último jogo"}
			continue
		}
		p := chanceVolta[m][faixaPerdidos(g)]
		if ate > 1 { // mais adiante há mais tempo para voltar
			p = 1 - math.Pow(1-p, float64(ate))
		}
		r[pid] = presumida{p, st}
	}
	return r
}

// ChanceProximo dá, em %, a chance de cada atleta fora ou em dúvida atuar no
// próximo jogo da equipe, pela situação no boletim dele ou pela última notícia.
func (t *Temporada) ChanceProximo(ref, corte string) map[int64]float64 {
	r, visto := map[int64]float64{}, map[int64]bool{}
	for i := range t.Jogos {
		j := &t.Jogos[i]
		if j.Data < ref || j.Final && corte == "" || corte != "" && j.Data <= corte {
			continue
		}
		for _, time := range []int64{j.Casa, j.Fora} {
			if visto[time] {
				continue
			}
			visto[time] = true
			lim, bol := limite(j, corte), t.boletimPara(j, corte)
			pst := t.ChancePorStatus(lim)
			for pid, l := range bol {
				if l.Time == time {
					if r[pid] = 100 * pst[l.Status]; l.Status == "Out" {
						r[pid] = 0
					}
				}
			}
			for pid, p := range t.presumir(time, j, lim, bol) {
				if p.chance != seguir {
					r[pid] = 100 * p.chance
				}
			}
		}
	}
	return r
}
