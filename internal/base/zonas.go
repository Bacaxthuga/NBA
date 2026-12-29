package base

import "math"

// Regiões da quadra, calculadas das coordenadas (décimos de pé, aro em 0,0).
const (
	ZRestrita = "Área restrita"
	ZGarrafao = "Garrafão"
	ZMediaE   = "Meia distância esq."
	ZMediaC   = "Meia distância central"
	ZMediaD   = "Meia distância dir."
	ZCantoE   = "Canto de 3 esq."
	ZCantoD   = "Canto de 3 dir."
	ZAlaE     = "Ala de 3 esq."
	ZAlaD     = "Ala de 3 dir."
	ZTopo     = "Topo de 3"
	ZFundo    = "Além do meio da quadra"
	ZSem      = "Sem localização"
)

var Zonas = []string{ZRestrita, ZGarrafao, ZMediaE, ZMediaC, ZMediaD, ZCantoE, ZCantoD, ZAlaE, ZTopo, ZAlaD, ZFundo}

// ZonaDe usa o valor da cesta para separar dois e três pontos; assim, um pé na
// linha não muda de região por arredondamento da coordenada.
func ZonaDe(x, y, val int, temLocal bool) string {
	if !temLocal {
		return ZSem
	}
	fx, fy := float64(x), float64(y)
	d := math.Hypot(fx, fy)
	if fy > 417 { // 47 pés da linha de fundo, com o aro a 5,25 pés dela
		return ZFundo
	}
	ang := math.Atan2(fx, math.Max(fy, 0.001)) * 180 / math.Pi
	if val == 3 {
		if fy <= 92 {
			if fx < 0 {
				return ZCantoE
			}
			return ZCantoD
		}
		if ang < -25 {
			return ZAlaE
		}
		if ang > 25 {
			return ZAlaD
		}
		return ZTopo
	}
	if d <= 40 {
		return ZRestrita
	}
	if math.Abs(fx) <= 80 && fy <= 137.5 {
		return ZGarrafao
	}
	if ang < -30 {
		return ZMediaE
	}
	if ang > 30 {
		return ZMediaD
	}
	return ZMediaC
}
