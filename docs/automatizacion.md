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
 
Para medir el tiempo de ejecución realizaré 30 pruebas por herramienta, mediante un bucle en Bash, utilizando el comando `time` para medir el tiempo real de ejecución y calculando la media de los resultados obtenidos.

### Búsqueda de herramientas

Para buscar gestores de tareas he consultado las siguientes
fuentes:

- [Awesome Go](https://awesome-go.com/build-automation/):
  donde he encontrado Task, xc, Mage, Goyek, Gilbert y taskctl.
- [Alternativas a Just](https://just.systems/man/en/alternatives-and-prior-art.html):
  donde he encontrado Make y otras alternativas como
  Task, Maid, Robo y Mask.
  
Me he decantado por comparar Make, xc, Task, taskctl, Mask y Robo ya que cumplen los requesitos y permiten realizar las pruebas sin instalar un entorno de programación adicional.
En el caso de Maid, ha sido descartado porque requiere Node.js, lo que supondría añadir otra dependencia al proyecto.
  
### Comparación de herramientas

Las pruebas se realizan en Ubuntu 24.04.

Con Make, he descargado y extraído el paquete disponible en los repositorios de Ubuntu.

Se ha instalado con "time (apt download make && dpkg-deb -x make_*.deb instalado)". 

El tiempo obtenido ha sido de 0,769 segundos.

![Instalación](capturas/make_instalacion.png)

El tiempo de ejecución ha sido de 0,002967 segundos.

![Ejecución](capturas/make_ejecucion.png)


Task lo he descargado y extraído el ejecutable desde su repositorio oficial de GitHub.

Se ha instalado con "time (wget https://github.com/go-task/task/releases/download/v3.55.0/task_linux_amd64.tar.gz && tar -xzf task_linux_amd64.tar.gz)". 

El tiempo obtenido ha sido de 3,424 segundos.

![Instalación](capturas/task_instalacion.png)

El tiempo de ejecución ha sido de 0,026400 segundos.

![Ejecución](capturas/task_ejecucion.png)


Al igual que Task, xc lo he descargado desde su repositorio oficial de GitHub.

Se ha instalado con "time (wget https://github.com/joerdav/xc/releases/download/v0.9.0/xc_0.9.0_linux_amd64.tar.gz && tar -xzf xc_0.9.0_linux_amd64.tar.gz)".

El tiempo obtenido ha sido de 2,209 segundos.

![Instalación](capturas/xc_instalacion.png)

El tiempo de ejecución ha sido de 0,003133 segundos.

![Ejecución](capturas/xc_ejecucion.png)

Para taskctl lo he descargado y extraído el ejecutable también desde su repositorio oficial de GitHub.

Se ha instalado con "time (wget -q https://github.com/taskctl/taskctl/releases/download/1.4.2/taskctl_1.4.2_linux_amd64.tar.gz -O /tmp/prueba_taskctl/taskctl.tar.gz && tar -xzf /tmp/prueba_taskctl/taskctl.tar.gz -C /tmp/prueba_taskctl && install -m 755 /tmp/prueba_taskctl/taskctl ~/.local/bin/taskctl)".

El tiempo obtenido ha sido de 1,496 segundos.

![Instalación](capturas/taskctl_instalacion.png)

El tiempo de ejecución ha sido de 0,003267 segundos.

![Ejecución](capturas/taskctl_ejecucion.png)

Para Mask he descargado y extraído el ejecutable desde su repositorio oficial de GitHub.

Se ha instalado con "time (curl -fsSL https://github.com/jacobdeichert/mask/releases/download/mask/0.11.7/mask-0.11.7-x86_64-unknown-linux-gnu.zip -o "$tmp/mask.zip" && unzip -q "$tmp/mask.zip" -d "$tmp" && install -m 755 "$(find "$tmp" -type f -name mask -print -quit)" ~/.local/bin/mask)".

El tiempo obtenido ha sido de 1,115 segundos.

![Instalación](capturas/mask_instalacion.png)

El tiempo medio de ejecución tras 30 pruebas ha sido de 0,002933 segundos.

![Ejecución](capturas/mask_ejecucion.png)


Para Robo también he descargado y extraído el ejecutable desde su repositorio oficial de GitHub.

Se ha instalado con "time (curl -fsSL https://github.com/tj/robo/releases/download/v0.8.0/robo_linux_amd64.gz -o "$tmp/robo.gz" && gzip -d "$tmp/robo.gz" && install -m 755 "$tmp/robo" ~/.local/bin/robo)".

El tiempo obtenido ha sido de 1,261 segundos.

![Instalación](capturas/robo_instalacion.png)

El tiempo medio de ejecución tras 30 pruebas ha sido de 0,003000 segundos.

![Ejecución](capturas/robo_ejecucion.png)

### Elección del gestor de tareas

Al final he decidido quedarme con Mask.

Ha obtenido el menor tiempo medio de ejecución y uno de los menores tiempos de instalación.

## Gestor de dependencias
### Búsqueda de herramientas

He encontrado varias gestores en [lista de gestores](https://go.googlesource.com/wiki/+/bc20d9d7e8ab45f9bebabd02cdae80bcb61291f2/PackageManagementTools.md)
Como bien indica la [Wiki de go](https://go.dev/wiki/Modules), desde la 1.14 se recomienda una migración a Go Modules, ademas otras herramientas,
como [govendor](https://github.com/kardianos/govendor) su propio creador dice de utilizar Go Modules, y otras de la misma lista anterior, directamente están archivadas, como es el caso de 
[dep](https://github.com/golang/dep) y [godep](https://github.com/tools/godep).

Las dependencias se especifican en el fichero `go.mod` y se descargan mediante `go mod download`.


