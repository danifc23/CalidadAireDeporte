# Automatización

## Búsqueda de gestores de tareas

Para buscar gestores de tareas he consultado las siguientes
fuentes:

- [Awesome Go](https://awesome-go.com/build-automation/):
  donde he encontrado Task, xc, Mage, Goyek, Gilbert y taskctl.
- [Alternativas a Just](https://just.systems/man/en/alternatives-and-prior-art.html):
  donde he encontrado Make y otras alternativas como
  Task, Maid, Robo y Mask.

Para el proyecto necesito un gestor de tareas que permita
ejecutar órdenes de terminal para automatizar la comprobación
de sintaxis del código Go.

He seleccionado las siguientes herramientas para realizar
la comparación:

- Make: permite definir tareas mediante un Makefile.
- Task: permite definir tareas mediante un fichero YAML.
- xc: permite definir tareas en un fichero Markdown.
- taskctl: permite definir tareas mediante YAML, JSON o TOML.

Estas herramientas permiten ejecutar órdenes de terminal
sin necesidad de implementar las tareas mediante código
adicional, como ocurre con Mage.

He descartado Just porque su forma de definir tareas
es similar a la de Make.

## Comparación de gestores de tareas

Para comparar Make, Task, xc y taskctl se tendrá en cuenta
el tiempo de instalación y el tiempo de ejecución
de la comprobación de sintaxis.

Las pruebas se realizan en Ubuntu 24.04.

### Make

He descargado y extraído el paquete disponible en
los repositorios de Ubuntu.

El tiempo obtenido ha sido de 0,769 segundos.

![Instalación](capturas/make_instalacion.png)

Para comprobar la sintaxis he utilizado la orden
`gofmt -e -l ./dominio >/dev/null`.

El tiempo de ejecución ha sido de 0,006 segundos.

![Ejecución](capturas/make_ejecucion.png)

### Task

He descargado y extraído el ejecutable desde su
repositorio oficial de GitHub.

El tiempo obtenido ha sido de 3,424 segundos.

![Instalación](capturas/task_instalacion.png)

Para comprobar la sintaxis he utilizado la misma
orden que con Make, `gofmt -e -l ./dominio >/dev/null`.

El tiempo de ejecución ha sido de 0,043 segundos.

![Ejecución](capturas/task_ejecucion.png)

### xc

He descargado y extraído el ejecutable desde su
repositorio oficial de GitHub.

El tiempo obtenido ha sido de 2,209 segundos.

![Instalación](capturas/xc_instalacion.png)

Para comprobar la sintaxis he utilizado la misma
orden que con Make y Task.

El tiempo de ejecución ha sido de 0,012 segundos.

![Ejecución](capturas/xc_ejecucion.png)

### taskctl

He descargado y extraído el ejecutable desde su
repositorio oficial de GitHub.

El tiempo obtenido ha sido de 1,667 segundos.

![Instalación](capturas/taskctl_instalacion.png)

Para comprobar la sintaxis he utilizado la misma
orden que con las herramientas anteriores.

El tiempo de ejecución ha sido de 0,008 segundos.

![Ejecución](capturas/taskctl_ejecucion.png)

### Elección del gestor de tareas
    - Make se instala en 0,769s, y se ejecuta en 0,006s
    - taskctl se instala en 1,667s y se ejecuta en 0,008s
    - Task se instala en 3,424s y se ejecuta en 0,043s
    - xc se instala en 2,209s y se ejecuta en 0,012s

Tras realizar las pruebas, he decidido utilizar Make
porque ha obtenido los menores tiempos tanto en la
descarga y extracción como en la ejecución de la tarea.

## Gestor de dependencias

Para gestionar las dependencias del proyecto utilizo Go Modules,
ya que es el gestor que incorpora Go y no requiere instalar
ninguna herramienta adicional.

Las dependencias se especifican en el fichero "go.mod"
y se descargan mediante "go mod download".
