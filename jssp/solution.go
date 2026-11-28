package jssp

import (
	"fmt"
	"strconv"
	"strings"
)

// used for consistency checks
const debug = false

type Solution struct {
	ins      *Instance
	digraph  *DiGraph
	makespan int
	cicledV  int
	cost     float64
	machines []*Operation
}

func NewSolution(i *Instance, jobs, machs []*Operation) *Solution {
	sol := &Solution{ins: i, machines: machs}
	sol.digraph = &DiGraph{jobs}
	sol.ComputeCost()
	return sol
}

// ComputeCost evaluates the solution's cost
func (s *Solution) ComputeCost() float64 {
	s.ins.evals++
	makespan, vic := s.digraph.Makespan()
	ms := float64(makespan)
	lb := float64(s.ins.LB)
	ub := float64(s.ins.UB)
	inCicle := float64(vic)

	c := (ms-lb)/(ub-lb) + lb*inCicle
	s.cost = c
	s.makespan = makespan
	s.cicledV = vic
	return c
}

func (s *Solution) Cost() float64 {
	return s.cost
}

func (s *Solution) Makespan() int {
	return s.makespan
}

func (s *Solution) Feasible() bool {
	return s.cicledV == 0
}

// Walk does k swaps in random machines
// Makes an evaluation just at the end. If its found to be unfeasible, it gets repaired
func (s *Solution) Walk(k int) *Solution {
	neigh := s.clone()
	for range k {
		mach := s.ins.rng.IntN(s.ins.M)
		pos := s.ins.rng.IntN(s.ins.OpsXMach - 1)
		neigh.swapMachine(mach, pos, pos+1)
	}
	neigh.ComputeCost()
	if neigh.cicledV > 0 {
		neigh.repair()
		neigh.ComputeCost()
	}
	if debug {
		neigh.debugCheck("Walk")
	}
	return neigh
}

func (s *Solution) swapMachine(mach, posA, posB int) {
	truePosA := mach*s.ins.OpsXMach + posA
	truePosB := mach*s.ins.OpsXMach + posB
	s.machines[truePosA], s.machines[truePosB] = s.machines[truePosB], s.machines[truePosA]

	s.reconfigure(truePosA)
	s.reconfigure(truePosB)
}

// reconfigures the machPos machine
func (s *Solution) reconfigure(machPos int) {
	id := s.machines[machPos].ID
	s.machines[machPos].InDegree = 0
	s.machines[machPos].NextMachine = -1
	s.machines[machPos].NextJob = -1
	if s.HasJobPredecessor(id) {
		s.digraph.Ops[id-1].NextJob = id
		s.machines[machPos].InDegree += 1
	}
	if s.HasMachinePredecessor(machPos) {
		s.machines[machPos-1].NextMachine = id
		s.machines[machPos].InDegree += 1
	}
	if s.HasJobSuccessor(id) {
		s.digraph.Ops[id].NextJob = id + 1
	}
	if s.HasMachineSuccessor(machPos) {
		idSucc := s.machines[machPos+1].ID
		s.machines[machPos].NextMachine = idSucc
	}
}

func (s *Solution) HasJobPredecessor(opID int) bool {
	return opID%s.ins.OpsXJob != 0
}

func (s *Solution) HasMachinePredecessor(machPos int) bool {
	return machPos%s.ins.OpsXMach != 0
}

func (s *Solution) HasJobSuccessor(opID int) bool {
	return (opID+1)%s.ins.OpsXJob != 0
}

func (s *Solution) HasMachineSuccessor(machPos int) bool {
	return (machPos+1)%s.ins.OpsXMach != 0
}

func (s *Solution) clone() *Solution {
	newDigraph := s.digraph.clone()
	newMachines := make([]*Operation, len(s.machines))
	for i, mOp := range s.machines {
		newMachines[i] = newDigraph.Ops[mOp.ID]
	}
	return &Solution{
		ins:      s.ins,
		digraph:  newDigraph,
		cost:     s.cost,
		makespan: s.makespan,
		cicledV:  s.cicledV,
		machines: newMachines,
	}
}

// repair makes a cicled solution feasible
func (s *Solution) repair() {
	ins := s.ins
	nOps := len(s.machines)
	orig := make([]*Operation, nOps)
	copy(orig, s.machines)

	rank := make([]int, nOps) // by ID: number of unscheduled operations in its machine (before them)
	pos := make([]int, nOps)  // by ID: original position in its machine
	for i, op := range orig {
		pos[op.ID] = i % ins.OpsXMach
		rank[op.ID] = i % ins.OpsXMach
	}

	nextOp := make([]int, ins.N) // how many jobs has the ith job processed
	rows := make([][]*Operation, ins.M)
	for step := 0; step < nOps; step++ {
		best, bestRank, ties := -1, 1<<30, 0
		// Each cicle, it schedules an operation for job j
		for j := 0; j < ins.N; j++ {
			if nextOp[j] >= ins.OpsXJob {
				continue
			}
			id := j * ins.OpsXJob + nextOp[j]
			if rank[id] < bestRank {
				best, bestRank, ties = id, rank[id], 1
			} else if rank[id] == bestRank {
				ties++
				if ins.rng.IntN(ties) == 0 {
					best = id
				}
			}
		}
		op := s.digraph.Ops[best]
		m := op.Machine
		rows[m] = append(rows[m], op)
		// Lowers rank for subsequent operations
		for q := pos[best] + 1; q < ins.OpsXMach; q++ {
			rank[orig[m * ins.OpsXMach + q].ID]-- 
		}
		nextOp[best / ins.OpsXJob]++
	}

	i := 0
	for _, row := range rows {
		for _, op := range row {
			s.machines[i] = op
			i++
		}
	}
	s.rebuildArcs()
}

// String creates a representation of the solution ordered by machine.
func (s *Solution) String() string {
	var b strings.Builder
	counter := 0
	for m := 0; m < s.ins.M; m++ {
		b.WriteRune('[')
		for o := 0; o < s.ins.OpsXMach; o++ {
			b.WriteRune('[')
			id := s.machines[counter].ID
			b.WriteString(strconv.Itoa(s.machines[counter].Job))
			b.WriteString(", ")
			posJob := id % s.ins.OpsXJob
			b.WriteString(strconv.Itoa(posJob))
			b.WriteString(", ")
			b.WriteString(strconv.Itoa(s.machines[counter].Span))
			b.WriteString("], ")
			counter++
		}
		b.WriteRune(']')
		b.WriteRune('\n')
	}
	b.WriteString("Makespan: ")
	b.WriteString(strconv.Itoa(s.makespan))
	b.WriteRune('\n')
	b.WriteString("Cost: ")
	b.WriteString(strconv.FormatFloat(s.cost, 'f', -1, 64))
	b.WriteRune('\n')
	b.WriteString("Feasible? ")
	if !s.Feasible() {
		b.WriteString("no")
	} else {
		b.WriteString("yes")
	}
	b.WriteRune('\n')
	return b.String()
}

// debugCheck checks the solutions consistency (only with debug = true).
func (s *Solution) debugCheck(origen string) {
	for i, op := range s.digraph.Ops {
		if op.ID != i || op.Job != i/s.ins.OpsXJob {
			panic(fmt.Sprintf("%s: IDs inconsistentes en %d (ID=%d Job=%d)",
				origen, i, op.ID, op.Job))
		}
	}
	for i, op := range s.machines {
		if s.digraph.Ops[op.ID] != op {
			panic(fmt.Sprintf("%s: machines[%d] no apunta al mismo objeto que digraph.Ops", origen, i))
		}
	}
	if !s.arcsConsistent() {
		panic(origen + ": arcos desincronizados")
	}
}

// rebuildArcs recalculates InDegree, NextJob and NextMachine in s.machines.
func (s *Solution) rebuildArcs() {
	for _, op := range s.digraph.Ops {
		op.InDegree, op.NextJob, op.NextMachine = 0, -1, -1
	}
	for _, op := range s.digraph.Ops {
		if op.ID%s.ins.OpsXJob != 0 {
			op.InDegree++
		}
		if (op.ID+1)%s.ins.OpsXJob != 0 {
			op.NextJob = op.ID + 1
		}
	}
	for i, op := range s.machines {
		if i%s.ins.OpsXMach != 0 {
			op.InDegree++
		}
		if (i+1)%s.ins.OpsXMach != 0 {
			op.NextMachine = s.machines[i+1].ID
		}
	}
}

// arcsConsistent returns false if archs do not correspond to s.machines
// (and corrects them).
func (s *Solution) arcsConsistent() bool {
	type st struct{ in, nj, nm int }
	antes := make([]st, len(s.digraph.Ops))
	for i, op := range s.digraph.Ops {
		antes[i] = st{op.InDegree, op.NextJob, op.NextMachine}
	}
	s.rebuildArcs()
	ok := true
	n := 0
	for i, op := range s.digraph.Ops {
		ahora := st{op.InDegree, op.NextJob, op.NextMachine}
		if antes[i] != ahora {
			ok = false
			if n < 5 {
				fmt.Printf("op %d (job %d): tenía %+v, debería %+v\n", i, op.Job, antes[i], ahora)
				n++
			}
		}
	}
	return ok
}
