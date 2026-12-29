package motor

import (
	"context"
	"log"
	"runtime"
	"runtime/debug"
	"time"
)

// Economizar troca um pouco de processador por menos memória. O limite é um
// alvo do coletor de lixo do Go, não uma trava.
func Economizar(limite int64) {
	debug.SetGCPercent(50)
	debug.SetMemoryLimit(limite)
}

// Folga libera mais memória para um trabalho pesado, como converter uma
// temporada, e devolve a função que volta ao limite anterior. No celular, fecha
// antes as temporadas que não estão em uso.
func (a *Acervo) Folga(limite int64) func() {
	if a.Limite > 0 && a.Limite <= 2 {
		a.mu.Lock()
		for len(a.uso) > 1 {
			delete(a.abertas, a.uso[0])
			a.uso = a.uso[1:]
		}
		a.mu.Unlock()
	}
	antes := debug.SetMemoryLimit(-1)
	if antes < limite {
		debug.SetMemoryLimit(limite)
	}
	return func() {
		debug.SetMemoryLimit(antes)
		debug.FreeOSMemory()
	}
}

// Repousar solta as temporadas abertas quando o programa fica parado e devolve
// a memória ao sistema. A última usada continua pronta.
func (a *Acervo) Repousar(ctx context.Context, depois time.Duration) {
	t := time.NewTicker(depois / 4)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
		if a.soltar(depois) {
			debug.FreeOSMemory()
			var m runtime.MemStats
			runtime.ReadMemStats(&m)
			if m.HeapAlloc > 600<<20 {
				log.Printf("memória ainda alta em repouso: %d MB", m.HeapAlloc>>20)
			}
		}
	}
}

// soltar age uma vez por parada: depois de solto, espera o próximo uso.
func (a *Acervo) soltar(depois time.Duration) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.usado.IsZero() || time.Since(a.usado) < depois {
		return false
	}
	a.usado = time.Time{}
	for len(a.uso) > 1 {
		delete(a.abertas, a.uso[0])
		a.uso = a.uso[1:]
	}
	return true
}
