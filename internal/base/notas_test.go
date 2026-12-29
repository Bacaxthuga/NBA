package base

import "testing"

func TestNotaPT(t *testing.T) {
	for en, pt := range map[string]string{
		"Waived G Kobe Bufkin.":                                                                    "Dispensou Kobe Bufkin.",
		"Signed G Caleb Love to a two-eay contract.":                                               "Assinou com Caleb Love em contrato two-way.",
		"Re-signed G Nick Smith Jr. to a contract.":                                                "Renovou com Nick Smith Jr.",
		"Signed F Tolu Smith to a rest-of-season contract.":                                        "Assinou com Tolu Smith até o fim da temporada.",
		"Signed Gs Dariq Whitehead and Toby Okani to 10-day contracts.":                            "Assinou com Dariq Whitehead e Toby Okani por 10 dias.",
		"Claimed C Tony Bradley off waivers.":                                                      "Recolheu Tony Bradley da lista de dispensa.",
		"Fired head coach Doug Christie.":                                                          "Demitiu o técnico Doug Christie.",
		"Acquired F Paul George from the Philadelphia 76ers in exchange for draft considerations.": "Recebeu Paul George do Philadelphia 76ers em troca de compensação de draft.",
		"Acquired G Eric Gordon from Philadelphia in exchange for a second-round pick swap.":       "Recebeu Eric Gordon de Philadelphia em troca de uma troca de posição na 2ª rodada.",
		// sem regra: devolve vazio e a tela mostra o original
		"Suspended F John Doe five games for conduct detrimental to the team.": "",
		"Waived F John Doe after failing a physical.":                          "",
		"Declined the option on G John Doe.":                                   "",
	} {
		if r := NotaPT(en); r != pt {
			t.Errorf("%s\n deu %q\n quer %q", en, r, pt)
		}
	}
}
