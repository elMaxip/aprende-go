package main

/*
	Puedes darle un nombre a las variables que vas a retornar
	directamente en la firma de la función. Go las inicializa
	automáticamente con su "valor cero" y te permite usar un
	return "limpio" (sin escribir las variables al lado).
*/

func rectanguloInfo(ancho, alto int) (area int, perimetro int) {
    // 'area' y 'perimetro' ya existen como variables locales aquí dentro
    area = ancho * alto
    perimetro = (ancho + alto) * 2
    return // Automáticamente retorna 'area' y 'perimetro'
}
