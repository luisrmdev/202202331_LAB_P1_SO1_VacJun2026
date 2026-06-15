#!/bin/bash

echo "Generando contenedores aleatoriamente..."

for i in {1..5}
do
    random=$(( $RANDOM % 3 ))
    
    case $random in
        0)
            echo "Creando contenedor $i: Alto Consumo RAM"
            docker run -d roldyoran/go-client
            ;;
        1)
            echo "Creando contenedor $i: Alto Consumo CPU"
            docker run -d alpine sh -c "while true; do echo '2^20' | bc > /dev/null; sleep 2; done"
            ;;
        2)
            echo "Creando contenedor $i: Bajo Consumo"
            docker run -d alpine sleep 240
            ;;
    esac
done

echo ""