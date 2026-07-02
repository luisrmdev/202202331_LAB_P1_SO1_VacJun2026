#!/bin/bash

cd /home/luisrmdev/Escritorio/202202331_LAB_P1_SO1_VacJun2026/kernel || { echo "Error: Directorio del kernel no encontrado"; exit 1; }
echo "Compilando módulo de telemetria..."
make clean && make all || { echo "Error: Fallo al compilar el módulo"; exit 1; }
echo "Insertando modulo en el kernel..."
sudo insmod ./modulo_telemetria.ko || { echo "Error: Fallo al cargar el módulo"; exit 1; }
echo "Módulo de telemetria cargado exitosamente."