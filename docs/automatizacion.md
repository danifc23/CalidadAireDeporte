# Automatización

## Comparación de gestores de tareas

Para comparar Make, Task y xc se tendrá en cuenta
el tiempo de instalación y el tiempo de ejecución
de la comprobación de sintaxis.

Las pruebas se realizan en Ubuntu 24.04.

### Make

Para probar Make he utilizado la versión 4.3.
He descargado y extraído el paquete disponible en
los repositorios de Ubuntu.

El tiempo obtenido ha sido de 0,769 segundos.

![Instalación](capturas/make_instalacion.png)

Para comprobar la sintaxis he utilizado la orden
`gofmt -e -l ./dominio >/dev/null`.

El tiempo de ejecución ha sido de 0,006 segundos.

![Ejecución](capturas/make_ejecucion.png)

### Task

Para probar Task he utilizado la versión 3.55.0.
He descargado y extraído el ejecutable desde su
repositorio oficial de GitHub.

El tiempo obtenido ha sido de 3,424 segundos.

![Instalación](capturas/task_instalacion.png)

Para comprobar la sintaxis he utilizado la misma
orden que con Make, `gofmt -e -l ./dominio >/dev/null`.

El tiempo de ejecución ha sido de 0,043 segundos.

![Ejecución](capturas/task_ejecucion.png)

### xc

Para probar xc he utilizado la versión 0.9.0.
He descargado y extraído el ejecutable desde su
repositorio oficial de GitHub.

El tiempo obtenido ha sido de 2,209 segundos.

![Instalación](capturas/xc_instalacion.png)

Para comprobar la sintaxis he utilizado la misma
orden que con Make y Task.

El tiempo de ejecución ha sido de 0,012 segundos.

![Ejecución](capturas/xc_ejecucion.png)
