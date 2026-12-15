# Automatización

## Gestor de tareas

### Requisitos
- Permitir automatizar la comprobación de sintaxis, la instalación de dependencias y futuras tareas del proyecto.
- Poder ejecutarse en Linux.
- Permitir su instalación y uso en el espacio del usuario, sin permisos de administrador.

### Criterios de comparación

En cuanto a estándares, make está definido por POSIX, mientras que Task, xc y taskctl no siguen dicha especificación. Go no exige utilizar un gestor de tareas concreto, por lo que no he descartado ninguna herramienta por este motivo.

He tenido en cuenta dos factores para escoger:
 - Tiempo de instalacion
 - Tiempo de ejecucion

El gestor ideal será el que consiga el menor de estos tiempos.

### Búsqueda de herramientas

Para buscar gestores de tareas he consultado las siguientes
fuentes:

- [Awesome Go](https://awesome-go.com/build-automation/):
  donde he encontrado Task, xc, Mage, Goyek, Gilbert y taskctl.
- [Alternativas a Just](https://just.systems/man/en/alternatives-and-prior-art.html):
  donde he encontrado Make y otras alternativas como
  Task, Maid, Robo y Mask.
  
Me he decantado por comparar Make, xc, Task y taskctl, ya que cumplen los requesitos y permiten realizar las pruebas sin instalar un entorno de programación adicional.
  
### Comparación de herramientas

Las pruebas se realizan en Ubuntu 24.04.

Con Make, he descargado y extraído el paquete disponible en los repositorios de Ubuntu.

El tiempo obtenido ha sido de 0,769 segundos.

![Instalación](capturas/make_instalacion.png)

El tiempo de ejecución ha sido de 0,006 segundos.

![Ejecución](capturas/make_ejecucion.png)


Task lo he descargado y extraído el ejecutable desde su repositorio oficial de GitHub.

El tiempo obtenido ha sido de 3,424 segundos.

![Instalación](capturas/task_instalacion.png)

El tiempo de ejecución ha sido de 0,043 segundos.

![Ejecución](capturas/task_ejecucion.png)


Al igual que Task, xc lo he descargado desde su repositorio oficial de GitHub.

El tiempo obtenido ha sido de 2,209 segundos.

![Instalación](capturas/xc_instalacion.png)


El tiempo de ejecución ha sido de 0,012 segundos.

![Ejecución](capturas/xc_ejecucion.png)

Para taskctl lo he descargado y extraído el ejecutable también desde su repositorio oficial de GitHub.

El tiempo obtenido ha sido de 1,667 segundos.

![Instalación](capturas/taskctl_instalacion.png)

El tiempo de ejecución ha sido de 0,008 segundos.

![Ejecución](capturas/taskctl_ejecucion.png)

### Elección del gestor de tareas

Al final he decidido quedarme con make

Ha sido el que ha obtenido el menor tiempo al instalarse, y en las pruebas de ejecución. 

## Gestor de dependencias
### Requisitos

- Ser compatible con la versión de Go utilizada en el proyecto.
- Permitir automatizar la descarga de dependencias.
- Recibir mantenimiento actualmente.

### Búsqueda de herramientas

He encontrado varias gestores en [lista de gestores](https://go.googlesource.com/wiki/+/bc20d9d7e8ab45f9bebabd02cdae80bcb61291f2/PackageManagementTools.md)
Como bien indica la [Wiki de go](https://go.dev/wiki/Modules), desde la 1.14 se recomienda una migración a Go Modules, ademas otras herramientas,
como [govendor](https://github.com/kardianos/govendor) su propio creador dice de utilizar Go Modules, y otras de la misma lista anterior, directamente están archivadas, como es el caso de 
[dep](https://github.com/golang/dep) y [godep](https://github.com/tools/godep).

### Elección del gestor de dependencias
Teniendo en cuenta lo anterior, que cumple los requesitos y que Go recomienda la migracion, he decidido quedarme con Go Modules

Las dependencias se especifican en el fichero `go.mod` y se descargan mediante `go mod download`.

