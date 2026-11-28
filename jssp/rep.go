package jssp

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

type Instance struct {
	UB       int // Upper bound
	LB       int // Lower bound
	N        int // number of jobs
	M        int // number of machines
	OpsXJob  int // number of operations per job
	OpsXMach int // number of operations per machine
	// Slice of operations ordered by jobs.
	// E.g. if operations per job is 5, job 0 is in indexes 0 to 4 (inclusive)
	Jobs []Operation
	// Slice of operations ordered by machines.
	// E.g. if operations per machine is 5, machine 0 is in indexes 0 to 4 (inclusive)
	Machines []Operation
	rng      *rand.Rand
	evals    int // número de evaluaciones del grafo realizadas
}

// Evals returns how many calls to ComputeCost() have been made
func (ins *Instance) Evals() int {
	return ins.evals
}

func NewInstance(textInstance string, rng *rand.Rand) (*Instance, error) {
	ins, err := ParseJSSP(textInstance)
	if err != nil {
		return nil, fmt.Errorf("Error creating instance. %w", err)
	}
	ins.rng = rng
	ins.Machines = ins.opsByMachine()
	ins.UB = ins.UpperBound()
	ins.LB = ins.LowerBound()
	ins.OpsXJob = len(ins.Jobs) / ins.N
	ins.OpsXMach = len(ins.Machines) / ins.M
	return &ins, nil
}

// opsByMachine returns the operations ordered by machines.
// It is stable since all IDs in a machine are sequentially increasing
func (ins *Instance) opsByMachine() []Operation {
	machs := slices.Clone(ins.Jobs)
	f := func(a, b Operation) int {
		if a.Machine < b.Machine {
			return -1
		}
		if a.Machine == b.Machine {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(machs, f)
	return machs
}

// UpperBound computes the instance's upper bound.
// It is given by the sum of the span of every operation
func (ins *Instance) UpperBound() int {
	sum := 0
	for _, v := range ins.Jobs {
		sum += v.Span
	}
	return sum
}

// LowerBound computes the instance's lower bound.
// It is given by the highest total span of a job or a machine if it is executed uninterrupted
func (ins *Instance) LowerBound() int {
	n := len(ins.Jobs) / ins.N
	m := len(ins.Machines) / ins.M
	return max(maxSlice(ins.Jobs, n), maxSlice(ins.Machines, m))
}

func maxSlice(s []Operation, n int) int {
	maxVal := 0
	partSum := 0
	for i := range s {
		if i%n == 0 {
			maxVal = max(partSum, maxVal)
			partSum = 0
		}
		partSum += s[i].Span
	}
	maxVal = max(partSum, maxVal)
	return maxVal
}

// RandomSol generates random solutions of the instance
// then, it uses repair to make them feasible.
func (ins *Instance) RandomSol() *Solution {
	x := make([]Operation, len(ins.Jobs))
	copy(x, ins.Jobs)
	jobSlice := pointerSlice(x)
	ins.connectJob(jobSlice)
	machPointers := make([]*Operation, len(jobSlice))
	copy(machPointers, jobSlice)
	slices.SortStableFunc(machPointers, func(a, b *Operation) int {
		if a.Machine < b.Machine {
			return -1
		}
		if a.Machine == b.Machine {
			return 0
		}
		return 1
	})
	machSlice := ins.connectMachine(machPointers)
	ns := NewSolution(ins, jobSlice, machSlice)
	if ns.cicledV > 0 {
		ns.repair()
		ns.ComputeCost()
	}

	if debug {
		ns.debugCheck("RandomSol")
	}
	return ns
}

func (ins *Instance) connectJob(op []*Operation) {
	opsJob := len(op) / ins.N
	for i := range op {
		if i%opsJob != opsJob-1 {
			op[i].NextJob = op[i].ID + 1
			op[i+1].InDegree += 1
		} else {
			op[i].NextJob = -1
		}
	}
}

// connectMachine connects the Operation objects given an *Operation slice
// returns the *Operation slice
func (ins *Instance) connectMachine(op []*Operation) []*Operation {
	machs := make([]*Operation, len(op))
	opsMach := len(op) / ins.M
	counter := 0
	for i := 0; i < ins.M; i++ {
		perm := ins.rng.Perm(opsMach)
		for j, v := range perm {
			actualInd := (i * opsMach) + v
			if j < len(perm)-1 {
				nextActualInd := (i * opsMach) + perm[j+1]
				op[actualInd].NextMachine = op[nextActualInd].ID
				op[nextActualInd].InDegree += 1
			}
			if j == len(perm)-1 {
				op[actualInd].NextMachine = -1
			}
			machs[counter] = op[actualInd]
			counter++
		}
	}
	return machs
}

func pointerSlice(op []Operation) []*Operation {
	pSlice := make([]*Operation, len(op))
	for i := range op {
		pSlice[i] = &op[i]
	}
	return pSlice
}

type Operation struct {
	ID int
	Machine int
	Job int
	Span int
	NextMachine int // Id of next machine in jobflow
	NextJob int // Id of next operation in jobflow
	InDegree int
	TEnd int
}
