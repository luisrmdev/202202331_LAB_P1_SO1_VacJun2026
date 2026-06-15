package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"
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
	cmdCompose := exec.Command("docker", "compose", "up", "-d")
	if err := cmdCompose.Run(); err != nil {
		fmt.Printf("Error al iniciar contenedores con docker compose: %v\n", err)
	}
	time.Sleep(5 * time.Second)
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		Password: "",
		DB: 0,
	})
	ctx := context.Background()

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
				esAltoConsRAM := strings.Contains(cmdLine, "/client")
				esAltoConsCPU := strings.Contains(cmdLine, "bc")
				esBajoConsumo := strings.Contains(cmdLine, "sleep 240")
				if !esAltoConsRAM && !esAltoConsCPU && !esBajoConsumo {
					continue
				}
				pid, _ := strconv.Atoi(infoProceso[0]);
				nombre := infoProceso[1]				
				vsz, _ := strconv.Atoi(infoProceso[3])
				rss, _ := strconv.Atoi(infoProceso[4])
				porcRAM := (float64(rss) / float64(metricasRAM.Total * 1024)) * 100.0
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

			/// 1. Guardar métricas generales de RAM
			rdb.Set(ctx, "ram_total", metricasRAM.Total, 0)
			rdb.Set(ctx, "ram_libre", metricasRAM.Libre, 0)
			rdb.Set(ctx, "ram_usada", metricasRAM.Usada, 0)

			// 2. Guardar en los Sorted Sets (Ranking Histórico Inmortal)
			// Guardará el PID como identificador y el % de RAM como puntuación
			for _, p := range altoConsumoRAM {
				rdb.ZAdd(ctx, "top_ram", redis.Z{
					Score:  p.Porc_RAM,
					Member: fmt.Sprintf("PID:%d", p.PID), 
				})
			}

			// Guardará el PID como identificador y los Ticks de CPU como puntuación
			for _, p := range altoConsumoCPU {
				rdb.ZAdd(ctx, "top_cpu", redis.Z{
					Score:  p.Porc_CPU,
					Member: fmt.Sprintf("PID:%d", p.PID),
				})
			}


			sort.Slice(altoConsumoRAM, func(i, j int) bool {
				return altoConsumoRAM[i].Porc_RAM > altoConsumoRAM[j].Porc_RAM
			})
			sort.Slice(altoConsumoCPU, func(i, j int) bool {
				return altoConsumoCPU[i].Porc_CPU > altoConsumoCPU[j].Porc_CPU
			})
			sort.Slice(bajoConsumo, func(i, j int) bool {
				return bajoConsumo[i].Porc_RAM > bajoConsumo[j].Porc_RAM
			})

			for len(bajoConsumo) > 3 {
				proceso := bajoConsumo[0]
				fmt.Printf("[GUILLOTINA] Matando Bajo Consumo PID: %d (RAM: %.2f%%)\n", proceso.PID, proceso.Porc_RAM)		
				syscall.Kill(proceso.PID, syscall.SIGKILL)		
				rdb.Incr(ctx, "contenedores_eliminados")	
				bajoConsumo = bajoConsumo[1:]
			}

			for (len(altoConsumoRAM) + len(altoConsumoCPU)) > 2 {				
				// Si la población de CPU es mayor que la de RAM, reducimos CPU
				if len(altoConsumoCPU) > len(altoConsumoRAM) {
					proceso := altoConsumoCPU[0]
					fmt.Printf("[KILL] Matando Alto Consumo CPU PID: %d (CPU: %.2f Ticks)\n", proceso.PID, proceso.Porc_CPU)
					syscall.Kill(proceso.PID, syscall.SIGKILL)
					rdb.Incr(ctx, "contenedores_eliminados")
					altoConsumoCPU = altoConsumoCPU[1:]
					
				// Si la población de RAM es mayor o igual a la de CPU, reducimos RAM
				} else {
					proceso := altoConsumoRAM[0]
					fmt.Printf("[KILL] Matando Alto Consumo RAM PID: %d (RAM: %.2f%%)\n", proceso.PID, proceso.Porc_RAM)
					syscall.Kill(proceso.PID, syscall.SIGKILL)
					rdb.Incr(ctx, "contenedores_eliminados")
					altoConsumoRAM = altoConsumoRAM[1:]
				}
			}

			exec.Command("docker", "container", "prune", "-f").Run()
			fmt.Println("[LIMPIEZA] Contenedores detenidos limpiados del sistema")
		}
		time.Sleep(20 * time.Second)
	}
}