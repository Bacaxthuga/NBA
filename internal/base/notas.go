package base

import (
	"regexp"
	"strings"
	"unicode"
)

type troca struct {
	re *regexp.Regexp
	pt string
}

func trocas(v ...string) []troca {
	var r []troca
	for i := 0; i < len(v); i += 2 {
		r = append(r, troca{regexp.MustCompile(v[i]), v[i+1]})
	}
	return r
}

const apelidos = `Hawks|Celtics|Nets|Hornets|Bulls|Cavaliers|Mavericks|Nuggets|Pistons|Warriors|Rockets|Pacers|Clippers|Lakers|Grizzlies|Heat|Bucks|Timberwolves|Pelicans|Knicks|Thunder|Magic|76ers|Suns|Trail Blazers|Kings|Spurs|Raptors|Jazz|Wizards`

// A ordem importa: primeiro erros de digitação da fonte, depois contratos,
// escolhas de draft e, por fim, as palavras soltas.
var notasPT = trocas(
	`’`, `'`, `\.\.+$`, `.`, `tw(?:po-w|o-e)ay`, `two-way`, `\bcontrac\b`, `contract`, ` might to `, ` to `, `(?i)\btwo-way contract`, `two-way contract`, `Rest-of-Season`, `rest-of-season`, `in exchange (Gs|Fs|Cs|[GFC]) `, `in exchange for `,
	// posições: a tabela já mostra o atleta, e a nota original fica na dica
	`\b(?:Minnesota|Detroit) ([GFC]) `, `$1 `, `\b(?:[GFC]s\.?|[PS][GF]|[GFC][/-][GFC]|[GFC]|forward|guard|center) ([A-ZÀ-Þ])`, `$1`,
	`^Signed head coach (.+?) to a contract extension`, `Renovou com o técnico $1`,
	`^Signed (.+?) off waivers after getting waived by `, `Assinou com $1 após a dispensa por `,
	`^Claimed (.+?) off waivers`, `Recolheu $1 da lista de dispensa`,
	`^Placed (.+?) on waivers`, `Colocou $1 na lista de dispensa`,
	`^Converted the contracts? of (.+?) to `, `Converteu o contrato de $1 to `,
	`^Converted (.+?)(?:'s)? contract to `, `Converteu o contrato de $1 to `,
	`^Converted (.+?) to `, `Converteu o contrato de $1 to `,
	`^Guaranteed (.+?)(?:'s)? full contract salary`, `Garantiu o salário integral de $1`,
	`^Exercised the third-year team options? on `, `Exerceu a opção do terceiro ano de `,
	`^Exercised the fourth-year team options? on `, `Exerceu a opção do quarto ano de `,
	`^Assigned (.+?) to the G[- ]League`, `Enviou $1 à G League`,
	`^Recalled (.+?) from the G[- ]League`, `Chamou $1 de volta da G League`,
	`^Traded (.+?) to `, `Enviou $1 to `,
	`^Announced the resignation of head coach `, `Anunciou o pedido de demissão do técnico `,
	`^Hired `, `Contratou `, `^Named `, `Nomeou `, `^Fired `, `Demitiu `,
	`as head coach`, `como técnico`, `head coach `, `o técnico `,
	`as executive vice president of basketball operations`, `como vice-presidente executivo de basquete`,
	`executive vice president of basketball operations `, `o vice-presidente executivo de basquete `,
	`as president and alternate governor`, `como presidente e representante suplente da equipe`,
	`as general manager`, `como gerente geral`, `general manager `, `o gerente geral `,
	`^Waived `, `Dispensou `, `^Re-signed `, `Renovou com `, `^Signed `, `Assinou com `, `^Acquired `, `Recebeu `, `\. Received `, `. Recebeu `,
	// contratos
	` to a contract for the remainder of the season`, ` até o fim da temporada`, ` to (?:a )?rest-of-season contracts?`, ` até o fim da temporada`,
	` to (?:a )?two-way contracts?`, ` em contrato two-way`, ` to (?:a )?(\d+)-day contracts?`, ` por $1 dias`,
	` to (?:a )?rookie[- ]scale (?:contract )?extensions?`, ` em extensão do contrato de calouro`, ` to (?:a )?rookie[- ]scale contracts?`, ` em contrato de calouro`,
	` to a veteran (?:contract )?extension`, ` em extensão de veterano`, ` to a multi-?year contract extension`, ` em extensão de vários anos`,
	` to (?:a )?multi-?year contracts?`, ` em contrato de vários anos`, ` to a (?:contract )?extension`, ` em extensão de contrato`, ` to an NBA contract`, ` em contrato padrão da NBA`, ` to (?:a )?contracts?`, ``,
	// draft e dinheiro
	`\ba (\d{4}) (?:second|2nd)[- ]round (?:draft )?pick`, `uma escolha de 2ª rodada de $1`, `\ba (\d{4}) (?:first|1st)[- ]round (?:draft )?pick`, `uma escolha de 1ª rodada de $1`,
	`\ba future second[- ]round (?:draft )?pick`, `uma escolha futura de 2ª rodada`, `\ba future first[- ]round (?:draft )?pick`, `uma escolha futura de 1ª rodada`,
	`\ba second[- ]round pick swap`, `uma troca de posição na 2ª rodada`, `\ba first[- ]round pick swap`, `uma troca de posição na 1ª rodada`,
	`\ba second[- ]round (?:draft )?pick`, `uma escolha de 2ª rodada`, `\ba first[- ]round (?:draft )?pick`, `uma escolha de 1ª rodada`,
	`\btwo (second|first)[- ]round picks`, `duas $1-round picks`, `\bthree (second|first)[- ]round picks`, `três $1-round picks`, `\bfour (second|first)[- ]round picks`, `quatro $1-round picks`,
	`2nd round picks in (\d{4}) and (\d{4})`, `escolhas de 2ª rodada de $1 e $2`, `second[- ]round picks`, `escolhas de 2ª rodada`, `first[- ]round picks`, `escolhas de 1ª rodada`,
	`draft considerations?`, `compensação de draft`, `cash considerations`, `dinheiro`, `\bcash\b`, `dinheiro`,
	// trocas
	` in a three-team trade that sent (.+?) to `, ` em troca entre três equipes que enviou $1 para `, `(?:, while)? (Dallas|Oklahoma City) received `, `; $1 recebeu `, `\.; `, `; `,
	` (?:in|as part of) a three[- ]team trade`, `, em troca entre três equipes`, ` to both teams`, ` para as duas equipes`,
	` and sent `, ` e enviou `, ` in exchange for `, ` em troca de `, ` for `, ` em troca de `,
	` from the `, ` do `, ` from ((?:[A-Z][\w.]* ){1,2}(?:`+apelidos+`))\b`, ` do $1`, ` from `, ` de `,
	` to the `, ` para o `, ` to `, ` para `, ` and `, ` e `, ` ,`, `,`, `,, `, `, `,
)

var (
	palavraRE = regexp.MustCompile(`[\p{L}\d][\p{L}\d'’.-]*`)
	// minúsculas que podem sobrar: as escritas acima e as partículas de nomes
	minusculasPT = func() map[string]bool {
		m := map[string]bool{}
		for _, s := range strings.Fields(`com o os a as à de do da e em na no por dias até fim temporada contrato two-way calouro extensão veterano vários anos após dispensa lista integral salário opção terceiro quarto ano
			pedido demissão técnico como vice-presidente executivo basquete presidente representante suplente equipe gerente geral padrão uma escolha escolhas futura rodada troca posição entre duas três quatro
			compensação draft dinheiro para equipes enviou volta que recebeu van der den la di al el dos`) {
			m[s] = true
		}
		return m
	}()
	inglesRE = regexp.MustCompile(`\b(Acquired|Traded|Waived|Signed|Re-signed|Exercised|Guaranteed|Converted|Claimed|Hired|Fired|Named|Placed|Assigned|Announced|Recalled|Released|Declined|Received|Contract|The)\b`)
)

// NotaPT traduz uma nota de movimentação por regras fixas. Se sobrar qualquer
// palavra que as regras não conhecem, devolve vazio e vale o texto original.
func NotaPT(s string) string {
	p := strings.TrimSpace(s)
	for _, t := range notasPT {
		p = t.re.ReplaceAllString(p, t.pt)
	}
	if inglesRE.MatchString(p) {
		return ""
	}
	for _, w := range palavraRE.FindAllString(p, -1) {
		w = strings.TrimRight(w, ".-'")
		if r := []rune(w); len(r) > 0 && unicode.IsLower(r[0]) && !minusculasPT[w] {
			return ""
		}
	}
	return strings.TrimRight(p, ". ") + "."
}
