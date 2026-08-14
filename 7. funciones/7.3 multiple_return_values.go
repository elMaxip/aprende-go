package main

import "fmt"

/*
	Como vimos con Comma-Ok Idiom, una función puede devolver múltiples valores
*/

func dividir(a, b float64) (float64, error) {
    if b == 0 {
        return 0, fmt.Errorf("no se puede dividir por cero")
    }
    return a / b, nil // 'nil' significa que no hay error
}
