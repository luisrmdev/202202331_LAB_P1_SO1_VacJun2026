# Manual Técnico

## 1. Descripción General

El sistema Telemetría y Gestión Autónoma de Contenedores es una arquitectura distribuida que consta de un Módulo en C, un Cronjob en Bash, un Daemon en Go y una capa de Persistencia con Valkey y Grafana mediante Docker Compose. Su propósito es monitorizar, gestionar y persistir información de contenedores simulados que generan diferentes niveles de carga sobre el sistema operativo, tomando decisiones automatizadas para mantener la estabilidad del sistema.

```mermaid
%%{init: {'theme': 'default', 'themeVariables': { 'fontSize': '18px'}}}%%
graph TD
    subgraph Sistema_Operativo_Host [Sistema Operativo Linux]
        CRON[Cronjob Bash] --> |Inyecta| CONT[Contenedores Docker Carga]
        MOD[Módulo en C] -.-> |Lee task_struct| KERNEL[Kernel Linux]
        MOD --> |Escribe Métricas| PROC[(Sistema de archivos /proc)]

        DAEMON[Daemon Gestor Go] --> |Lee y Parsea| PROC
        DAEMON --> |Aplica syscall.Kill| CONT
    end

    subgraph Docker_Compose [Persistencia y Visualización]
        DAEMON --> |ZADD/SET| VALKEY[(Valkey / Redis)]
        GRAFANA[Grafana] --> |Consulta Top y Stats| VALKEY
    end
```

## 2. Módulo de Kernel

Este componente actúa como un sensor de bajo nivel. Utiliza la estructura del kernel task_struct para iterar sobre los procesos activos del sistema, extrayendo métricas vitales como el PID, nombre del contenedor, consumo de RAM y ticks de CPU. Una vez recolectada esta información, el módulo expone la data de manera estructurada enviándola al sistema de archivos virtual /proc.

## 3. Cronjob y Bash

Se utiliza un script en Bash programado mediante crontab para ejecutarse cada 2 minutos. Este script tiene la tarea de inyectar contenedores aleatorios que emulan distintos tipos de carga en el sistema:

- **Estrés de RAM:** Utilizando la imagen go-client.
- **Estrés de CPU:** Utilizando la imagen de alpine con la calculadora matemática bc.
- **Bajo Consumo:** Utilizando una imagen alpine en espera mediante el comando sleep.

## 4. Daemon (Go)

Este es el motor de toma de decisiones de la arquitectura. Su lógica de toma de decisiones detalla que:

1. Se leen y parsean constantemente los datos desde /proc.
2. Se utilizan arreglos ordenados de mayor a menor consumo, para tener siempre al mayor infractor en la posición inicial.
3. Se utiliza una lógica de equilibrio, para la destrucción: Si hay exceso de procesos de Alto Consumo, se elimina un contenedor del grupo dominante mediante la llamada nativa syscall.Kill(), garantizando que se mantenga la diversidad y que siempre sobrevivan 2 de Alto Consumo y 3 de Bajo Consumo.

### 4.1. Lógica de Toma de Decisiones

El núcleo del Daemon radica en su capacidad para tomar decisiones autónomas y mantener la estabilidad del sistema cumpliendo la restricción estricta: mantener siempre 3 contenedores de bajo consumo y 2 de alto consumo.
Para lograr esto, el algoritmo no elimina contenedores al azar, sino que implementa una lógica de Equilibrio de Poblaciones y Castigo al Mayor Infractor:

1. **Clasificación y Ordenamiento:** Al leer los procesos, los clasifica en 3 arreglos (altoConsumoRAM, altoConsumoCPU, bajoConsumo). Inmediatamente, utiliza sort.Slice con el operador > para ordenarlos de mayor a menor. Esto garantiza que el proceso en la posición 0 siempre sea el que más recursos está consumiendo de su respectiva categoría.
2. **Equilibrio:** Si la suma de contenedores de alto consumo supera el límite de 2, el Daemon evalúa qué población es más grande. Aplica la función nativa syscall.Kill(proceso.PID, syscall.SIGKILL) al contenedor en la posición 0 de la población mayor, forzando al sistema a equilibrarse en 1 de RAM y 1 de CPU.

**Diagrama de Flujo de la Guillotina:**

```mermaid
graph TD
    A[Lectura en /proc] --> B[Parseo y Clasificación]
    B --> C1[Slices: Alto RAM]
    B --> C2[Slices: Alto CPU]
    B --> C3[Slices: Bajo Consumo]

    C1 --> D[sort.Slice de Mayor a Menor >]
    C2 --> D
    C3 --> D

    D --> E{¿Bajo Consumo > 3?}
    E -- Sí --> F[Matar bajoConsumo en índice 0]
    F --> E

    E -- No --> G{¿Alto Consumo Total > 2?}
    G -- Sí --> H{¿Población CPU > RAM?}
    H -- Sí --> I[Matar altoConsumoCPU en índice 0]
    H -- No --> J[Matar altoConsumoRAM en índice 0]

    I --> G
    J --> G

    G -- No --> K[Limpieza con 'docker container prune']
    K --> L[Fin de Ciclo - Esperar]
```

## 5. Persistencia y Visualización

La infraestructura general de visualización se levanta utilizando Docker Compose. Detalla la conexión con Valkey utilizando la estructura de datos ZADD para guardar el Top Histórico. El uso de Sorted Sets permite que, aunque los contenedores mueran en Go, su registro máximo se guarde a perpetuidad para graficarse en Grafana.

### 5.1. Flujo de Transferencia de Información

**(Daemon ➔ Valkey ➔ Grafana)**

Para cumplir con la persistencia histórica exigida, el Daemon en Go no envía los datos de forma plana, sino que aprovecha las estructuras de datos avanzadas de Redis/Valkey utilizando el cliente github. com/redis/go-redis/v9.
El flujo de información obedece las siguientes reglas algorítmicas:

1. **Métricas Estáticas:** La memoria RAM general se sobreescribe en cada ciclo utilizando el comando estándar SET. Grafana simplemente lee este valor numérico.
2. **Métricas Históricas:** Para los contenedores de alto consumo, no se utiliza SET, ya que esto borraría el historial de los contenedores eliminados. En su lugar, el código extrae porciones de información y las inyecta utilizando Sorted Sets mediante la función rdb.ZAdd.

**Código de main.go:**

```go
// Guardar métricas generales de RAM
rdb.Set(ctx, "ram_total", metricasRAM.Total, 0)
rdb.Set(ctx, "ram_usada", metricasRAM.Usada, 0)

// Guardar en los Sorted Sets
for _, p := range altoConsumoRAM {
    rdb.ZAdd(ctx, "top_ram", redis.Z{
        Score:  p.Porc_RAM,
        Member: fmt.Sprintf("PID:%d | ID:%s", p.PID, p.CmdLine),
    })
}
```

Al utilizar ZAdd, el porcentaje de consumo entra como la puntuación y la etiqueta concatenada entra como el miembro. Del otro lado, Grafana utiliza el comando ZRANGE solicitando exactamente los 5 miembros con mayor puntuación histórica, sin importar si Go ya ejecutó el comando de kill sobre ellos.

**Diagrama de Transferencia de Datos:**

```mermaid
%%{init: {'theme': 'default', 'themeVariables': { 'fontSize': '18px'}}}%%
sequenceDiagram
    participant Daemon as Daemon Gestor (Go)
    participant Valkey as BD Persistente (Valkey)
    participant Grafana as Dashboard (Grafana)

    rect rgba(0, 150, 255, 0.1)
    Note over Daemon, Grafana: Envío de Datos (Cada Ciclo en Go)
    Daemon->>Valkey: rdb.Set("ram_total", 7669)
    Daemon->>Valkey: rdb.ZAdd("top_ram", Score: 0.13, Member: "PID:205 | ID:/client")
    Valkey-->>Daemon: Confirmación de Escritura (OK)
    end

    rect rgba(0, 255, 150, 0.1)
    Note over Valkey, Grafana: Consumo de Datos (Auto-refresh)
    Grafana->>Valkey: Consulta: GET ram_total
    Valkey-->>Grafana: Retorna valor numérico (Stat Card)

    Grafana->>Valkey: Consulta: ZRANGE top_ram 0 4 REV WITHSCORES
    Valkey-->>Grafana: Retorna Top 5 Histórico de Mayor a Menor
    Grafana-->>Grafana: Renderiza Pie Chart con Etiquetas
    end
```
