package main

import (
	"fmt"
	"os"
	"os/exec"
	"sort"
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
		data, err := os.ReadFile("/proc/" + proc_name)
		if err != nil {
			fmt.Printf("Error al leer /proc/%s: %v\n", proc_name, err)
		} else {
			contenido := strings.TrimSpace(string(data))
			//fmt.Println(contenido)
			lineas := strings.Split(contenido, "\n")
			infoRAM := strings.Split(lineas[0], ",")
			if len(infoRAM) < 3 {
				fmt.Printf("Error: formato de datos de RAM incorrecto en /proc/%s\n", proc_name)
				time.Sleep(20 * time.Second)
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

			altoConsumoRAM := []Proceso{}
			altoConsumoCPU := []Proceso{}
			bajoConsumo := []Proceso{}
			for i := 1; i < len(lineas); i++ {
				infoProceso := strings.Split(lineas[i], ",")
				if len(infoProceso) < 7 {
					fmt.Printf("Error: formato de datos de proceso incorrecto en /proc/%s\n", proc_name)
					continue
				}
				cmdLine := infoProceso[2]
				esAltoConsRAM := strings.Contains(cmdLine, "go-client")
				esAltoConsCPU := strings.Contains(cmdLine, "bc")
				esBajoConsumo := strings.Contains(cmdLine, "sleep 240")
				if !esAltoConsRAM && !esAltoConsCPU && !esBajoConsumo {
					continue
				}
				pid, _ := strconv.Atoi(infoProceso[0]);
				nombre := infoProceso[1]				
				vsz, _ := strconv.Atoi(infoProceso[3])
				rss, _ := strconv.Atoi(infoProceso[4])
				porcRAM, _ := strconv.ParseFloat(infoProceso[5], 64)
				porcCPU, _ := strconv.ParseFloat(infoProceso[6], 64)
				procesoTemp := Proceso{
					PID: pid,
					Nombre: nombre,
					CmdLine: cmdLine,
					VSZ: vsz,
					RSS: rss,
					Porc_RAM: porcRAM,
					Porc_CPU: porcCPU,
				}
				if esAltoConsRAM {
					altoConsumoRAM = append(altoConsumoRAM, procesoTemp)
				}
				if esAltoConsCPU {
					altoConsumoCPU = append(altoConsumoCPU, procesoTemp)
				}
				if esBajoConsumo {
					bajoConsumo = append(bajoConsumo, procesoTemp)
				}
			}
			fmt.Printf("Procesos con alto consumo de RAM: %d\n", len(altoConsumoRAM))
			fmt.Printf("Procesos con alto consumo de CPU: %d\n", len(altoConsumoCPU))
			fmt.Printf("Procesos con bajo consumo: %d\n", len(bajoConsumo))

			sort.Slice(altoConsumoRAM, func(i, j int) bool {
				return altoConsumoRAM[i].Porc_RAM > altoConsumoRAM[j].Porc_RAM
			})
			sort.Slice(altoConsumoCPU, func(i, j int) bool {
				return altoConsumoCPU[i].Porc_CPU > altoConsumoCPU[j].Porc_CPU
			})
			sort.Slice(bajoConsumo, func(i, j int) bool {
				return bajoConsumo[i].Porc_RAM < bajoConsumo[j].Porc_RAM
			})

			for len(bajoConsumo) > 3 {
				proceso := bajoConsumo[0]
				fmt.Printf("[GUILLOTINA] Matando Bajo Consumo PID: %d (RAM: %.2f%%)\n", proceso.PID, proceso.Porc_RAM)		
				exec.Command("kill", "-9", strconv.Itoa(proceso.PID)).Run()				
				bajoConsumo = bajoConsumo[1:]
			}

			for (len(altoConsumoRAM) + len(altoConsumoCPU)) > 2 {
				
				if len(altoConsumoRAM) > 0 && len(altoConsumoCPU) > 0 {
					if altoConsumoRAM[0].Porc_RAM > altoConsumoCPU[0].Porc_CPU {
						proceso := altoConsumoRAM[0]
						fmt.Printf("[GUILLOTINA] Matando Alto Consumo RAM PID: %d (RAM: %.2f%%)\n", proceso.PID, proceso.Porc_RAM)
						exec.Command("kill", "-9", strconv.Itoa(proceso.PID)).Run()
						altoConsumoRAM = altoConsumoRAM[1:]
					} else {
						proceso := altoConsumoCPU[0]
						fmt.Printf("[GUILLOTINA] Matando Alto Consumo CPU PID: %d (CPU: %.2f%%)\n", proceso.PID, proceso.Porc_CPU)
						exec.Command("kill", "-9", strconv.Itoa(proceso.PID)).Run()
						altoConsumoCPU = altoConsumoCPU[1:]
					}
				
				} else if len(altoConsumoRAM) > 0 {
					proceso := altoConsumoRAM[0]
					fmt.Printf("[GUILLOTINA] Matando Alto Consumo RAM PID: %d (RAM: %.2f%%)\n", proceso.PID, proceso.Porc_RAM)
					exec.Command("kill", "-9", strconv.Itoa(proceso.PID)).Run()
					altoConsumoRAM = altoConsumoRAM[1:]
				
				} else if len(altoConsumoCPU) > 0 {
					proceso := altoConsumoCPU[0]
					fmt.Printf("[GUILLOTINA] Matando Alto Consumo CPU PID: %d (CPU: %.2f%%)\n", proceso.PID, proceso.Porc_CPU)
					exec.Command("kill", "-9", strconv.Itoa(proceso.PID)).Run()
					altoConsumoCPU = altoConsumoCPU[1:]
				}
			}

			exec.Command("docker", "container", "prune", "-f").Run()
			fmt.Println("[LIMPIEZA] Contenedores detenidos limpiados del sistema")
		}
		time.Sleep(20 * time.Second)
	}
}