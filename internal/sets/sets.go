// Package sets lists the sets of a stack's models that llama-swap's capacity
// router may keep loaded together: the router adds up each model's declared
// capacities against the pools, so a set it admits is one whose figures fit,
// not one known to load. measure -sets loads them to check.
package sets

import (
	"fmt"
	"slices"
	"sort"

	"github.com/rullopat/multi-gufo/internal/stack"
	"github.com/rullopat/multi-gufo/internal/swapconfig"
)

// TightMiB is how little free memory makes a set tight: less than the most
// headroom measure adds to one model, so the set fits only if every figure
// in it holds.
const TightMiB = 4 * 1024

// MaxSets bounds the search: a stack with many small models and large pools
// has more sets than are worth listing.
const MaxSets = 1_000_000

// Set is models loaded together and what they take from each pool.
type Set struct {
	// Models are in the stack's order.
	Models []string
	// Use is the summed capacities, by pool.
	Use map[string]int
}

// Plan is every set the pools admit, for one stack.
type Plan struct {
	Pools map[string]int
	// Fitting counts the sets whose figures fit, single models included.
	Fitting int
	// Maximal are the fitting sets no other model fits beside, tightest
	// (least free memory) first.
	Maximal []Set
	// Apart lists, for each model, the models it can't be loaded beside.
	Apart map[string][]string
}

// FreeMiB is the memory the set leaves in the pool.
func (p *Plan) FreeMiB(s Set) int {
	return p.Pools[swapconfig.PoolMemory] - s.Use[swapconfig.PoolMemory]
}

// Tight reports whether the set leaves less than TightMiB of memory.
func (p *Plan) Tight(s Set) bool { return p.FreeMiB(s) < TightMiB }

// New finds the sets of the stack's models.
func New(st *stack.Stack) (*Plan, error) {
	names := st.ModelNames()
	pools := swapconfig.Pools(st)
	caps := make([]map[string]int, len(names))
	for i, name := range names {
		caps[i] = swapconfig.Capacities(st.Models[name])
	}
	fits := func(use map[string]int, c map[string]int) bool {
		for pool, n := range c {
			if limit, ok := pools[pool]; ok && use[pool]+n > limit {
				return false
			}
		}
		return true
	}

	p := &Plan{Pools: pools, Apart: map[string][]string{}}
	for i := range names {
		for j := range names {
			if i != j && !fits(caps[i], caps[j]) {
				p.Apart[names[i]] = append(p.Apart[names[i]], names[j])
			}
		}
	}

	// Depth-first over the models in order; a branch ends where the next
	// model doesn't fit, so only fitting sets are visited.
	var tooMany bool
	var chosen []int
	use := map[string]int{}
	var visit func(from int)
	visit = func(from int) {
		if tooMany {
			return
		}
		if len(chosen) > 0 {
			p.Fitting++
			if p.Fitting > MaxSets {
				tooMany = true
				return
			}
			if p.maximal(chosen, use, caps, fits) {
				set := Set{Use: map[string]int{}}
				for _, i := range chosen {
					set.Models = append(set.Models, names[i])
				}
				for pool, n := range use {
					set.Use[pool] = n
				}
				p.Maximal = append(p.Maximal, set)
			}
		}
		for i := from; i < len(names); i++ {
			if !fits(use, caps[i]) {
				continue
			}
			for pool, n := range caps[i] {
				use[pool] += n
			}
			chosen = append(chosen, i)
			visit(i + 1)
			chosen = chosen[:len(chosen)-1]
			for pool, n := range caps[i] {
				use[pool] -= n
			}
		}
	}
	visit(0)
	if tooMany {
		return nil, fmt.Errorf("more than %d sets of models fit the pools: too many to list", MaxSets)
	}
	sort.SliceStable(p.Maximal, func(i, j int) bool {
		return p.FreeMiB(p.Maximal[i]) < p.FreeMiB(p.Maximal[j])
	})
	return p, nil
}

// maximal reports whether no model outside chosen fits beside it.
func (p *Plan) maximal(chosen []int, use map[string]int, caps []map[string]int, fits func(map[string]int, map[string]int) bool) bool {
	for i := range caps {
		if !slices.Contains(chosen, i) && fits(use, caps[i]) {
			return false
		}
	}
	return true
}
