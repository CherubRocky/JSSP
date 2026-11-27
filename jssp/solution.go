package jssp

import (
	"strconv"
	"strings"
	"fmt"
)

type Solution struct {
	ins *Instance
	digraph *DiGraph
	makespan int
	cicledV int
	cost float64
	machines []*Operation
}

func NewSolution(i *Instance, jobs, machs []*Operation) *Solution {
	sol := &Solution{ins: i, machines: machs,}
	sol.digraph = &DiGraph{jobs}
	sol.ComputeCost()
	return sol
}

func (s *Solution) ComputeCost() float64 {
	makespan, vic := s.digraph.Makespan()
	ms := float64(makespan)
	lb := float64(s.ins.LB)
	ub := float64(s.ins.UB)
	inCicle := float64(vic)

	c := (ms - lb) / (ub - lb) + lb * inCicle
	s.cost = c
	s.makespan = makespan
	s.cicledV = vic

	// fmt.Printf("ms: %f, lb: %f, ub: %f, inCicle: %f\n", ms, lb, ub, inCicle)
	return c
}

func (s *Solution) Cost() float64 {
	if s.cost < 0 {
		return s.ComputeCost()
	}
	return s.cost
}

func (s *Solution) Neighbour() *Solution {
	neigh := s.clone()
	machSelected := s.ins.rng.IntN(s.ins.M)
	machOp1 := s.ins.rng.IntN(s.ins.OpsXMach)
	machOp2 := s.ins.rng.IntN(s.ins.OpsXMach)
	for machOp1 == machOp2 {
		machOp2 = s.ins.rng.IntN(s.ins.OpsXMach)
	}
	neigh.swapMachine(machSelected, machOp1, machOp2)
	neigh.ComputeCost()

	neigh.debugCheck("Neighbour")
	return neigh
}

func (s *Solution) swapMachine(mach, posA, posB int) {
	truePosA := mach * s.ins.OpsXMach + posA
	truePosB := mach * s.ins.OpsXMach + posB
	tmp := s.machines[truePosA]
	// put b in original position a
	s.machines[truePosA] = s.machines[truePosB]
	// put a in original position b
	s.machines[truePosB] = tmp

	// reconfigure
	s.reconfigure(truePosA)
	s.reconfigure(truePosB)
}

func (s *Solution) reconfigure(machPos int) {
	id := s.machines[machPos].ID
	s.machines[machPos].InDegree = 0
	s.machines[machPos].NextMachine = -1
	s.machines[machPos].NextJob = -1
	if s.HasJobPredecessor(id) {
		s.digraph.Ops[id - 1].NextJob = id
		s.machines[machPos].InDegree += 1
	}
	if s.HasMachinePredecessor(machPos) {
		s.machines[machPos - 1].NextMachine = id
		s.machines[machPos].InDegree += 1
	}
	if s.HasJobSuccessor(id) {
		s.digraph.Ops[id].NextJob = id + 1
	}
	if s.HasMachineSuccessor(machPos) {
		idSucc := s.machines[machPos + 1].ID
		s.machines[machPos].NextMachine = idSucc
	}
}

func (s *Solution) HasJobPredecessor(opID int) bool {
	if opID % s.ins.OpsXJob == 0 {
		return false
	}
	return true
}

func (s *Solution) HasMachinePredecessor(machPos int) bool {
	if machPos % s.ins.OpsXMach == 0 {
		return false
	}
	return true
}

func (s *Solution) HasJobSuccessor(opID int) bool {
	if (opID + 1) % s.ins.OpsXJob == 0 {
		return false
	}
	return true
}

func (s *Solution) HasMachineSuccessor(machPos int) bool {
	if (machPos + 1) % s.ins.OpsXMach == 0 {
		return false
	}
	return true
}

func (s *Solution) clone() *Solution {
	newDigraph := s.digraph.clone()
	newMachines := make([]*Operation, len(s.machines))
	for i, mOp := range s.machines {
		newMachines[i] = newDigraph.Ops[mOp.ID]
	}
	newSol := &Solution{
		ins: s.ins,
		digraph: newDigraph,
		cost: s.cost,
		machines: newMachines,
	}
	return newSol
}

func (s *Solution) Fly() *Solution {
	neigh := s.clone()
	
	machSelected := s.ins.rng.IntN(s.ins.M)
	startIdx := machSelected * s.ins.OpsXMach

	k := s.ins.OpsXMach / 3
	if k < 2 {
		k = 2 // if instance too small
	}

	// if OpsXMach too small, trivial swap
	if s.ins.OpsXMach < 4 {
		posA := s.ins.rng.IntN(s.ins.OpsXMach)
		posB := s.ins.rng.IntN(s.ins.OpsXMach)
		neigh.swapMachine(machSelected, posA, posB)
		neigh.ComputeCost()
		return neigh
	}

	// cherry pick start indexes
	b1 := s.ins.rng.IntN(s.ins.OpsXMach - 2 * k + 1)
	b2 := b1 + k + s.ins.rng.IntN(s.ins.OpsXMach - (b1 + k) - k + 1)

	// swap
	for i := 0; i < k; i++ {
		tmp := neigh.machines[startIdx + b1 + i]
		neigh.machines[startIdx + b1 + i] = neigh.machines[startIdx + b2 + i]
		neigh.machines[startIdx + b2 + i] = tmp
	}

	neigh.reconfigureMachineBlock(machSelected)
	
	neigh.ComputeCost()

	neigh.debugCheck("Fly")
	return neigh
}

func (s *Solution) reconfigureMachineBlock(mach int) {
	start := mach * s.ins.OpsXMach
	end := start + s.ins.OpsXMach

	for i := start; i < end; i++ {
		op := s.machines[i]

		op.InDegree = 0
		
		if op.ID % s.ins.OpsXJob != 0 {
			op.InDegree++
		}

		if i > start {
			op.InDegree++
		}

		// connect to next op
		if i < end - 1 {
			op.NextMachine = s.machines[i + 1].ID
		} else {
			op.NextMachine = -1
		}
	}
}

func (s *Solution) Feasible() bool {
	return s.cicledV == 0
}


// String creates a representation of the solution ordered by machine.
func (s *Solution) String() string {
	var b strings.Builder
	counter := 0
	for m := 0; m < s.ins.M; m++ {
		b.WriteRune('[')
		for o := 0; o < s.ins.OpsXMach; o++ {
			b.WriteRune('[')
			// Writing operation data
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


// Cheat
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
	if !s.arcsConsistent() { // la de rebuildArcs de antes
		panic(origen + ": arcos desincronizados")
	}
}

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

// arcsConsistent devuelve false si los arcos no correspondían a s.machines
// (y los deja corregidos).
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
