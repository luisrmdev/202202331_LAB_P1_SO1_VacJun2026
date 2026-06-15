# Manual de Usuario

1. Instalacion de dependencias
Para inicializar el proyecto y descargar el cliente de bases de datos es necesario ejecutar los comandos indicados en el directorio local.
```bash
go mod init
go get github.com/redis/go-redis/v9
```

2. Modulo de Kernel
La compilacion del sistema demanda el uso del constructor de base. De forma seguida es obligatorio el uso de privilegios superiores para operar la insercion. Para revisar salidas, la operacion de lectura apunta a la ruta de procesos.
```bash
make
sudo insmod modulo_telemetria.ko
cat /proc/continfo_pr1_so1_202202331
```

3. Automatizacion (Cronjob)
Para aplicar las directivas automaticas el operador invocara al script de rutinas en la terminal de usuario.
```bash
crontab -e
```

4. Orquestacion
La subida integral de la plataforma demanda situarse en la carpeta persistente y operar el comando desacoplado.
```bash
docker compose up -d
```

5. Ejecucion del Daemon
Para procesar las llamadas al sistema obligatoriamente se debe levantar el controlador empleando permisos profundos de ejecucion.
```bash
sudo go run main.go
```

6. Visualizacion
El entorno principal recae sobre la maquina local. Se ingresara desde el navegador usando contrasenas admin para ambos campos obligatorios.
```text
http://localhost:3000
```
La configuracion del punto focal para los datos estara regida estrictamente hacia la direccion mostrada a continuacion.
```text
redis://db-valkey:6379
```
