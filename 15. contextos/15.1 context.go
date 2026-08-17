package main

/*
	El paquete context sirve para gestionar el ciclo de vida, la cancelación y los límites de tiempo (deadlines)
	de los procesos, además de permitir compartir datos específicos a lo largo de una cadena de llamadas.

	Go ofrece dos funciones para crear contextos vacíos:
	- context.Background(): es el contexto raíz. Se usa al inicio de la aplicación (función main) o en la entrada
	de las peticiones.

	- context.TODO(): se usa como marcador de posición cuando no estás seguro de qué contexto usar o si la función
	aún está en desarrollo.

	Plazos y cancelaciones:
	Permite que una goroutina principal le avisa a otras secundarias que deben detener su ejecución porque ya no es
	necesario su resultado. Hay tres formas de aplicar esto: puntos 15.2 y 15.3

	Los servidores HTTP de Go adjunta un contexto a cada petición. Si el usuario cancela o cierra el navegador, el contexto
	se cancela. Librerías de bases de datos usan esto para ahorrar recursos. Si el cliente cancela la petición y la base de
	datos está gastando recursor en algo, al cerrar el contexto este dejará de gastar recursos.
*/