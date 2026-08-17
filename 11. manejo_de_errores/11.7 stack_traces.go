package main

import (
	"fmt"

	"github.com/pkg/errors"
)

/*
	Los errores nativos de Go no guardan la línea de código donde ocurrieron. Para
	solucionar esto en entornos reales, se suele usar la librería externa github.com/pkg/errors
	para adjuntar la pila de llamadas (stack trace).
*/

func funcionInterna() error {
	// Con errors.New de este paquete, se captura automáticamente el Stack Trace
	return errors.New("error interno grave")
}

func funcionMedia() error {
	err := funcionInterna()
	if err != nil {
		return errors.Wrap(err, "error en capa media") // Envuelve manteniendo el rastro
	}
	return nil
}

func main() {
	err := funcionMedia()
	if err != nil {
		// Usar %+v (en lugar de %v) le dice a Go que imprima todo el rastro de líneas y archivos
		fmt.Printf("Rastro completo del error:\n%+v\n", err)
	}
}
