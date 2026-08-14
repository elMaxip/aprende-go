package main

import "fmt"

/*
	La interfaz nativa de Go es extremadamente simple. Cualquier estructura
	que implemente el método Error() string se convierte automáticamente en
	un error válido. Esto permite crear errores personalizados con más datos
*/

// Creamos nuestra propia estructura de error
type ErrorConCodigo struct {
	Codigo  int
	Mensaje string
}

// Implementamos el método de la interfaz 'error' propia de Go
func (e ErrorConCodigo) Error() string {
	return fmt.Sprintf("[Código %d]: %s", e.Codigo, e.Mensaje)
}

func validarUsuario(edad int) error {
	if edad < 18 {
		return ErrorConCodigo{Codigo: 403, Mensaje: "Usuario menor de edad"}
	}
	return nil
}

func main() {
	err := validarUsuario(15)
	if err != nil {
		fmt.Println(err) // Imprime: [Código 403]: Usuario menor de edad. Imprime eso por que usa "Error()", tras bambalinas llama a ese método.
	}
}
