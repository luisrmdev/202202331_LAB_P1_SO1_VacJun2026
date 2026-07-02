# Manual de Usuario

Este manual contiene las instrucciones de terminal exactas y paso a paso para la evaluación del sistema Telemetría y Gestión Autónoma de Contenedores.

## Paso 1: Compilación e Inyección del Módulo de Kernel

Esta acción compila el módulo y lo inyecta en el kernel para leer los procesos, verificando su funcionamiento leyendo el proc. Abra una terminal en la raíz del proyecto y diríjase a la carpeta del kernel para compilar:

```bash
make
sudo insmod modulo_telemetria.ko
cat /proc/continfo_pr1_so1_202202331
```

## Paso 2: Automatización - Cronjob

Para inyectar contenedores de carga que el proyecto usará para evaluar consumos. Abra su editor de cron:

```bash
crontab -e
```

Pegue la siguiente línea para que el script corra cada 2 minutos:

```bash
*/2 * * * * /ruta/a/tu/generador.sh
```

## Paso 3: Ejecución del Daemon de Go

El daemon levanta la infraestructura por sí solo y toma la decisión de limpieza. Se requiere el comando con sudo para poder emitir las señales de kill al sistema operativo.

```bash
sudo go run main.go
```

## Paso 4: Visualización en Grafana

Para observar el dashboard entrar a:

```text
http://localhost:3000
```

Inicia sesión con las credenciales por defecto (`admin`/`admin`), conectar la base de datos Redis apuntando a `valkey:6379`, y visualizar el dashboard.
