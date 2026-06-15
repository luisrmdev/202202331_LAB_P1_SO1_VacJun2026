# Sistemas Operativos 1

# Proyecto 1 - Sistema de Telemetría y Control de Contenedores

#### Luis Mario Ramírez Chiquival

#### Carnet: 202202331

Sistema diseñado para monitorizar el consumo de RAM y regular la población de contenedores en Docker empleando métricas directas del Kernel.

## Ejecución

### 1. Módulo del Kernel

Desde la carpeta de kernel:

```bash
make
sudo insmod modulo_telemetria.ko
```

### 2. Controlador Daemon

Desde la carpeta daemon:

```bash
sudo go run main.go
```

## Visualización

Grafana está en el puerto 3000 de la máquina:

- **URL:** http://localhost:3000
