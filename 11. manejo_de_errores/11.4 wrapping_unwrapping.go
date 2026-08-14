package main

import (
	"errors"
	"fmt"
)

/*
	Desde Go 1.13, puedes "envolver" un error dentro de otro usando %w para añadir contexto.
	Luego, usas errors.Is para verificar si el error original está dentro de la cadena, o
	errors.As para extraerlo a un tipo específico.
*/

var ErrBaseDeDatos = errors.New("error de conexión a la BD")

func consultarPerfil() error {
	errOriginal := ErrBaseDeDatos
	// Envolvemos el error original añadiendo contexto
	return fmt.Errorf("fallo al obtener perfil: %w", errOriginal)
}

func main() {
	err := consultarPerfil()
	fmt.Println("Error completo:", err)

	// Comprobamos si el error original sigue ahí dentro
	if errors.Is(err, ErrBaseDeDatos) {
		fmt.Println("¡Causa raíz identificada: Problema de Base de Datos!")
	}
}
