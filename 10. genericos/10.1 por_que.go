package main

/*
	Antes de los genéricos, si querías una función para sumar los
	elementos de un slice de enteros y otra para un slice de decimales,
	tenías que duplicar el código o recurrir a any (lo cual sumaba
	ineficiencia y Type Assertions).
*/

// Tienes que escribir dos funciones casi idénticas para tipos distintos
func SumarEnteros(numeros []int) int {
	var total int
	for _, v := range numeros {
		total += v
	}
	return total
}

func SumarFloats(numeros []float64) float64 {
	var total float64
	for _, v := range numeros {
		total += v
	}
	return total
}

/*
	Los genéricos te permiten escribir una sola función que trabaje con
	múltiples tipos de forma segura y eficiente desde la compilación.
*/
