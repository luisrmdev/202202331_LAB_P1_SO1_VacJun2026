package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type RAM struct {
	Total int
	Libre int
	Usada int
}

type Proceso struct {
	PID int
	Nombre string
	CmdLine string
	VSZ int
	RSS int
	Porc_RAM float64
	Porc_CPU float64
}

func main() {
	fmt.Println("Iniciando Daemon de Telemetria..")
	const proc_name = "continfo_pr1_so1_202202331"
	for {
		data, err := os. ReadFile("/proc/" + proc_name)
		if err != nil {
			fmt.Printf("Error al leer /proc/%s: %v\n", proc_name, err)
		} else {
			contenido := strings.TrimSpace(string(data))
			//fmt.Println(contenido)
			lineas := strings.Split(contenido, "\n")
			infoRAM := strings.Split(lineas[0], ",")
			if len(infoRAM) < 3 {
				fmt.Printf("Error: formato de datos de RAM incorrecto en /proc/%s\n", proc_name)
				continue
			}
			ramTotal, _ := strconv.Atoi(infoRAM[0])
			ramLibre, _ := strconv.Atoi(infoRAM[1])
			ramusada, _ := strconv.Atoi(infoRAM[2])
			metricasRAM := RAM{
				Total: ramTotal,
				Libre: ramLibre,
				Usada: ramusada,
			}
			fmt.Printf("RAM Total: %d MB, RAM Libre: %d MB, RAM Usada: %d MB\n", metricasRAM.Total, metricasRAM.Libre, metricasRAM.Usada)

			procesos := []Proceso{}
			for i := 1; i < len(lineas); i++ {
				infoProceso := strings.Split(lineas[i], ",")
				if len(infoProceso) < 7 {
					fmt.Printf("Error: formato de datos de proceso incorrecto en /proc/%s\n", proc_name)
					continue
				}
				cmdLine := infoProceso[2]
				if !strings.Contains(cmdLine, "docker run") && !strings.Contains(cmdLine, "roldyoran/go-client") && !strings.Contains(cmdLine, "alpine") {
					continue
				}
				pid, _ := strconv.Atoi(infoProceso[0]);
				nombre := infoProceso[1]				
				vsz, _ := strconv.Atoi(infoProceso[3])
				rss, _ := strconv.Atoi(infoProceso[4])
				porcRAM, _ := strconv.ParseFloat(infoProceso[5], 64)
				porcCPU, _ := strconv.ParseFloat(infoProceso[6], 64)
				procesos = append(procesos, Proceso{
					PID: pid,
					Nombre: nombre,
					CmdLine: cmdLine,
					VSZ: vsz,
					RSS: rss,
					Porc_RAM: porcRAM,
					Porc_CPU: porcCPU,
				})
			}
			fmt.Println("Número de procesos:", len(procesos))
		}
		time.Sleep(20 * time.Second)
	}
}