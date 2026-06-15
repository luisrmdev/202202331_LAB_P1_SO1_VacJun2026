#!/bin/bash

cmd_alto_ram="docker run -d roldyoran/go-client"
cmd_alto_CPU="docker run -d alpine sh -c \"while true; do echo '2^20' | bc > /dev/null; sleep 2; done\""
cmd_bajo="docker run -d alpine sleep 240"

echo "Generando contenedores aleatoriamente...\n"

for i in {1..5}
do
    echo "Contenedor $i:"
    random=$(( $RANDOM % 3))
    case $random in
        0)
            echo "  Creando contenedor con alto consumo de RAM."
            eval $cmd_alto_ram
            ;;
        1)
            echo "  Creando contenedor con alto consumo de CPU."
            eval $cmd_alto_CPU
            ;;
        2)
            echo "  Creando contenedor con bajo consumo de recursos."
            eval $cmd_bajo
            ;;
    esac
done
echo "\n"