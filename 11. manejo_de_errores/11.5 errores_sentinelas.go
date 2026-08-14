package main

import (
	"errors"
	"fmt"
)

/*
	Son variables globales predefinidas que representan un estado de error
	específico y conocido. Permiten al código llamante tomar decisiones
	exactas comparándolos directamente.
*/

// Definición de errores centinela (suelen empezar con "Err")
var (
	ErrContrasenaIncorrecta = errors.New("la contraseña no coincide")
	ErrUsuarioBloqueado     = errors.New("la cuenta está suspendida")
)

func login(user, pass string) error {
	if user == "admin" && pass != "1234" {
		return ErrContrasenaIncorrecta
	}
	return nil
}

func main() {
	err := login("admin", "wrong_pass")

	// Comparación directa con el centinela
	if err == ErrContrasenaIncorrecta {
		fmt.Println("Sugerencia: Intenta recuperar tu contraseña.")
	}
}
