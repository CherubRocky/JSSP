package cs

import (
	"math"
	"math/rand/v2"
)

// An egg represents a solution of the problem
type Egg interface {
	Walk(k int) Egg // we get k neighbours movements, and just after that, an evaluation
	Cost() float64 // gets the cost of the egg
	Makespan() int // gets the makespan of the egg
	Feasible() bool // indicates if the solution is feasible
	String() string // string representation of the egg
}

type EggFactory func() Egg

// Config gathers the algorithm's params
type Config struct {
	Seed uint64
	Nests int
	MaxEvals int // limit of how many times cost is called
	PA float64 // probability of an egg getting ditched
	Beta float64 // parameter for the Pareto distribution
	KMax int     // maximum of movements when doing a walk
}

// Point records an improvement in the cost of a solution.
type Point struct {
	Evals    int
	Makespan int
	Feasible bool
}

type CuckooSearch struct {
	cfg     Config
	Hatch   EggFactory // A function that gets random solutions
	evals   func() int // how many evals have been made
	Nests   []Egg
	BestSol Egg
	History []Point // The history of improvement in bestsol
	rng     *rand.Rand
}

func NewCuckooSearch(cfg Config, f EggFactory, evals func() int) *CuckooSearch {
	generator := rand.New(rand.NewPCG(cfg.Seed, 1))
	cs := &CuckooSearch{
		cfg:   cfg,
		Hatch: f,
		evals: evals,
		rng:   generator,
	}
	cs.InitNests()
	return cs
}

func (c *CuckooSearch) InitNests() {
	c.Nests = make([]Egg, c.cfg.Nests)
	for i := range c.Nests {
		c.Nests[i] = c.Hatch()
		c.updateBest(c.Nests[i])
	}
}

func (c *CuckooSearch) updateBest(e Egg) {
	if c.BestSol == nil || e.Cost() < c.BestSol.Cost() {
		c.BestSol = e
		c.History = append(c.History, Point{c.evals(), e.Makespan(), e.Feasible()})
	}
}

func (c *CuckooSearch) Search() Egg {
	for c.evals() < c.cfg.MaxEvals {
		c.layEggs()
	}
	return c.BestSol
}

// layEggs: each cuckoo hatchs (Lévy flight) and it is put against a random nest
// then, the ditching phase begins.
func (c *CuckooSearch) layEggs() {
	n := len(c.Nests)
	for i := range c.Nests {
		if c.evals() >= c.cfg.MaxEvals {
			return
		}
		nEgg := c.flight(c.Nests[i])

		j := c.rng.IntN(n - 1)
		if j >= i {
			j++
		}
		if nEgg.Cost() <= c.Nests[j].Cost() {
			c.Nests[j] = nEgg
			c.updateBest(nEgg)
		}
	}
	c.rejectEggs()
}

// rejectEggs ditches every nest with probabilty PA
// the new egg layed in the nest is obtained through a flight
func (c *CuckooSearch) rejectEggs() {
	for i := range c.Nests {
		if c.evals() >= c.cfg.MaxEvals {
			return
		}
		if c.Nests[i] == c.BestSol {
			continue
		}
		if c.rng.Float64() < c.cfg.PA {
			donor := c.Nests[c.rng.IntN(len(c.Nests))]
			c.Nests[i] = donor.Walk(c.cfg.KMax)
			c.updateBest(c.Nests[i])
		}
	}
}

// flight: discrete Lévy Flight. The k movements obtained through
// a Pareto distribution (weighted tail): almost always k=1, rarely a bigger number.
func (c *CuckooSearch) flight(e Egg) Egg {
	u := 1 - c.rng.Float64() // in (0,1]
	kf := math.Pow(u, -1/c.cfg.Beta)
	k := int(min(kf, float64(c.cfg.KMax)))
	return e.Walk(k)
}
