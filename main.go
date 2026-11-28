package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"

	"github.com/CherubRocky/JSSP/cli"
	"github.com/CherubRocky/JSSP/cs"
	"github.com/CherubRocky/JSSP/jssp"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	seed := flag.Uint64("seed", 4, "semilla (entero positivo)")
	filePath := flag.String("file", "instances/JSSP_40_40.txt", "ruta de la instancia")
	nests := flag.Int("nests", 20, "número de nidos")
	maxEvals := flag.Int("evals", 200000, "presupuesto de evaluaciones")
	pa := flag.Float64("pa", 0.05, "probabilidad de abandono de un nido, en [0, 1)")
	beta := flag.Float64("beta", 1.5, "forma de la cola de Pareto")
	kmax := flag.Int("kmax", 10, "tope de movimientos por vuelo")
	csvPath := flag.String("csv", "", "si se da, guarda la convergencia en este CSV")
	flag.Parse()

	sins, err := cli.MyReadFile(*filePath)
	if err != nil {
		return fmt.Errorf("Error reading instance file %s: %w", *filePath, err)
	}

	rng := rand.New(rand.NewPCG(*seed, 0))
	ins, err := jssp.NewInstance(sins, rng)
	if err != nil {
		return fmt.Errorf("Error parsing instance file %s: %w", *filePath, err)
	}

	// we tell cs how to get new, fresh eggs (random solution)
	var f cs.EggFactory = func() cs.Egg {
		return eggAdapter{ins.RandomSol()}
	}

	cfg := cs.Config{
		Seed:*seed,
		Nests: *nests,
		MaxEvals: *maxEvals,
		PA: *pa,
		Beta: *beta,
		KMax: *kmax,
	}
	cuckooSearch := cs.NewCuckooSearch(cfg, f, ins.Evals)
	best := cuckooSearch.Search()

	fmt.Printf("Best solution:\n%s", best.String())
	fmt.Printf("Makespan: %d (LB %d)\n", best.Makespan(), ins.LB)
	fmt.Printf("Feasible: %v\n", best.Feasible())
	fmt.Printf("Evaluations: %d\n", ins.Evals())

	if *csvPath != "" {
		file, err := os.Create(*csvPath)
		if err != nil {
			return fmt.Errorf("Error creating %s: %w", *csvPath, err)
		}
		defer file.Close()
		fmt.Fprintln(file, "evals,makespan,feasible")
		for _, p := range cuckooSearch.History {
			fmt.Fprintf(file, "%d,%d,%v\n", p.Evals, p.Makespan, p.Feasible)
		}
	}
	return nil
}

// Adapter for solutions
type eggAdapter struct {
	*jssp.Solution
}

func (a eggAdapter) Walk(k int) cs.Egg { return eggAdapter{a.Solution.Walk(k)} }
