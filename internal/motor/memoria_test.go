package motor

import (
	"testing"
	"time"
)

func TestSoltarMemoria(t *testing.T) {
	a := &Acervo{abertas: map[int]*Temporada{1: {}, 2: {}, 3: {}}, uso: []int{1, 3, 2}}
	if a.soltar(time.Minute) {
		t.Error("nunca usado, não há o que soltar")
	}
	a.usado = time.Now()
	if a.soltar(time.Minute) || len(a.abertas) != 3 {
		t.Error("soltou em uso")
	}
	a.usado = time.Now().Add(-2 * time.Minute)
	if !a.soltar(time.Minute) || len(a.abertas) != 1 || a.abertas[2] == nil || a.soltar(time.Minute) {
		t.Error("deveria ficar só com a última usada, uma vez", a.uso)
	}
}
