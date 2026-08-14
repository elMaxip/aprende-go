package main

import (
	"errors"
	"fmt"
)

/*
	errors.New: Es la forma más básica de crear un error con un texto estático de tu elección.
	fmt.Errorf: Te permite dar formato al texto del error. Es ideal si necesitas incluir variables dinámicas en el mensaje del error.
*/

func main() {
	// 1. Mensaje estático simple
	errEstatico := errors.New("conexión fallida")
	fmt.Println(errEstatico)

	// 2. Mensaje dinámico con formato
	idUsuario := 4521
	errDinamico := fmt.Errorf("el usuario con ID %d no existe en la base de datos", idUsuario)
	fmt.Println(errDinamico)
}
