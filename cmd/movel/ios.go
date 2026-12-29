//go:build ios && cgo

package main

// #include <stdlib.h>
import "C"

import (
	"log"
	"time"
)

// QuadraIniciar devolve o endereço da tela ou "ERRO: motivo". Quem chama libera o texto com free.
//
//export QuadraIniciar
func QuadraIniciar(temporadas, pasta, saida, fuso *C.char) *C.char {
	return C.CString(iniciar("ios", C.GoString(temporadas), "", C.GoString(pasta), C.GoString(saida), C.GoString(fuso)))
}

//export QuadraRede
func QuadraRede(cobrada C.int) { medida.Store(cobrada != 0) }

// QuadraTela acompanha a entrada e a saída do aplicativo da tela.
//
//export QuadraTela
func QuadraTela(visivel C.int) {
	oculto.Store(visivel == 0)
	mu.Lock()
	defer mu.Unlock()
	if app == nil {
		return
	}
	if visivel == 0 {
		app.Pausar()
		return
	}
	for i := 0; ; i++ {
		err := app.Retomar()
		if err == nil || i == 20 {
			if err != nil {
				log.Println("porta local:", err)
			}
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
}
