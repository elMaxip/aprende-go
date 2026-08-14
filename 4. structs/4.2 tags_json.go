package main

import (
	"encoding/json"
	"fmt"
)

/*
	Las Struct Tags (etiquetas de estructura) son metadatos que añades a los
	campos de un struct. Sirven para darle instrucciones a otras librerías
	(como el codificador de JSON de Go) sobre cómo deben tratar esos campos
	al transformar los datos.

	En Go, para que un campo sea público (visible para la librería JSON),
	su nombre debe empezar con mayúscula. Las etiquetas te permiten transformar
	esos nombres en mayúsculas a minúsculas estándar de JSON.
*/

type Usuario struct {
    // El tag se escribe entre comillas invertidas `json:"nombre_en_json"`
    Nombre string `json:"first_name"`
    Email  string `json:"email"`
    // "omitempty" significa: si el campo está vacío (valor cero), no lo incluyas en el JSON
    Clave  string `json:"-"`          // El guion "-" significa: ignora este campo por completo en el JSON
    Clave2 string `json:"id,omitempty"` 
}

func main() {
    u := Usuario{
        Nombre: "Sofía",
        Email:  "sofia@example.com",
        Clave:  "secreto123",
    }

    // Convertir el Struct a un texto JSON (Marshal)
    bytesJSON, _ := json.Marshal(u)
    
    // Imprime: {"first_name":"Sofía","email":"sofia@example.com"}
    // Nota cómo 'Clave' desapareció y los nombres cambiaron a minúsculas
    fmt.Println(string(bytesJSON)) 
}