package motor

type pesosModelo struct {
	Treino       string
	Mando, Sigma float64
	X            []float64
}

// Gerado por tools/pesos.py. A ordem é a de NomesAtrib.
var pesos = pesosModelo{
	Treino: "14150 jogos de 2012–13 a 2022–23",
	Mando:  2.21217,
	Sigma:  12.6747,
	X:      []float64{0.283717, -1.43181, 1.48212, 0.208087, -0.528578, 1.24518, 0.0712858, 0.204386, -0.18158, 0.175005, -0.250582, 0.214189, 0.0335392, 0.231517, 0.387007, 0.231542, -0.11878, -0.290457, 0.121333},
}
