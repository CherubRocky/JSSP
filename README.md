# Job Shop Scheduling con Cuckoo Search

**Autor:** Rodrigo Zaldivar Alanis
**Institución:** Facultad de Ciencias, UNAM
**Materia:** Heurísticas de optimización combinatoria

Solucionador del *Job Shop Scheduling Problem* (JSSP) que minimiza el makespan
con una versión discreta de **Cuckoo Search**, escrita en Go.

## Requisitos

- Go. El proyecto se desarrolló y se probó con `go1.27.0 linux/amd64`
  (como mínimo se necesita Go 1.22, por `math/rand/v2` y por el uso de
  `range` sobre enteros).
- Conexión a internet la primera vez, para que `go mod tidy` descargue la única
  dependencia externa (`github.com/gammazero/deque`).

## Preparación y compilación

Desde la raíz del proyecto (donde está `main.go`):

```bash
# Solo si el proyecto no trae go.mod:
go mod init github.com/CherubRocky/JSSP

# Descarga las dependencias:
go mod tidy

# Compila el ejecutable:
go build -o solver .
```

Esto genera el ejecutable `solver` en el directorio actual. Si el repositorio
ya incluye `go.mod` y `go.sum`, basta con `go mod tidy` y `go build -o solver .`.

## Ejecución

Con los valores por defecto (instancia `instances/JSSP_40_40.txt`, semilla 4):

```bash
./solver
```

Ejemplo con todos los parámetros explícitos:

```bash
./solver --file instances/JSSP_40_40.txt --seed 1 --nests 20 --evals 200000 \
         --pa 0.05 --beta 1.5 --kmax 10 --pcrit 0.5 --csv corrida.csv
```

También se puede correr sin compilar:

```bash
go run . --evals 20000
```

### Parámetros

| Parámetro | Por defecto | Descripción |
|---|---|---|
| `--file` | `instances/JSSP_40_40.txt` | Ruta de la instancia |
| `--seed` | `4` | Semilla (entero positivo); fija la corrida para reproducirla |
| `--nests` | `20` | Número de nidos (tamaño de la población) |
| `--evals` | `200000` | Presupuesto de evaluaciones del grafo (criterio de paro) |
| `--pa` | `0.05` | Probabilidad de abandonar un nido, en [0, 1) |
| `--beta` | `1.5` | Forma de la cola de la distribución de Pareto del vuelo de Lévy (menor = saltos más grandes) |
| `--kmax` | `10` | Tope de movimientos por vuelo |
| `--pcrit` | `0.5` | Probabilidad de que un movimiento sea un intercambio sobre la ruta crítica (0 = todos al azar, 1 = todos sobre la ruta crítica) |
| `--csv` | *(vacío)* | Si se indica, guarda en ese archivo la convergencia (`evals,makespan,feasible`) |

`--csv` crea el archivo, pero no los directorios: si usas una ruta como
`resultados/s1.csv`, primero crea la carpeta con `mkdir resultados`.

### Formato de la instancia

Texto plano. La primera línea tiene `N M` (número de trabajos y de máquinas).
Cada una de las siguientes `N` líneas describe un trabajo como pares
`máquina duración`, en el orden en que se ejecutan sus operaciones. Las
máquinas se numeran desde 0.

### Salida

El programa imprime:

- La mejor solución encontrada: una fila por máquina, con tripletas
  `[trabajo, número de operación, duración]` en el orden de ejecución.
- `Makespan` de la mejor solución y la cota inferior (`LB`) de la instancia.
- Si la solución es factible (`Feasible: true`).
- Número de evaluaciones realizadas.

### Varias semillas

Para repetir el experimento con distintas semillas:

```bash
mkdir -p resultados
for s in $(seq 1 30); do
  ./solver --seed $s --csv resultados/s$s.csv > resultados/s$s.txt
done
```

## Descripción breve del algoritmo

- **Representación:** una solución es el orden de las operaciones en cada
  máquina. Se evalúa como un grafo disyuntivo: el makespan es el camino más
  largo, calculado con un recorrido topológico (Kahn), que también detecta
  ciclos (soluciones infactibles).
- **Costo:** makespan normalizado con las cotas inferior y superior, más una
  penalización por cada operación atrapada en un ciclo.
- **Vuelo de Lévy discreto:** el número de movimientos `k` se saca de una
  distribución de Pareto (cola pesada, parámetros `--beta` y `--kmax`): casi
  siempre pocos movimientos y, de vez en cuando, un salto grande.
- **Vecindad:** cada movimiento intercambia dos operaciones adyacentes de una
  máquina, ya sea al azar o sobre la ruta crítica (`--pcrit`).
- **Reparación:** las soluciones iniciales se generan con órdenes de máquina
  aleatorios y se reparan para que sean factibles; lo mismo ocurre con
  cualquier vecino que cree un ciclo. La búsqueda explora solo soluciones
  factibles.
- **Cuckoo Search:** cada cuco pone un huevo (vuelo de Lévy) que compite contra
  un nido distinto al azar; se abandona cada nido con probabilidad `--pa`
  (salvo el mejor) y se repone con una mutación fuerte de otro nido.
- **Paro:** por número de evaluaciones (`--evals`).

## Estructura del proyecto

```
.
├── main.go          # lectura de parámetros y ejecución
├── bestsol40_40.txt # codificación acordada de la solución
├── cli/             # lectura de archivos
├── cs/              # Cuckoo Search (independiente del problema)
├── jssp/            # instancia, solución, grafo y evaluación del makespan
├── report/          # reporte con los resultados obtenidos
└── instances/       # instancias de prueba
```

## Nota para depuración

En `jssp/solution.go` existe la constante `debug` (por defecto `false`). Con
`debug = true` se activan verificaciones de consistencia internas, que hacen la
ejecución considerablemente más lenta.