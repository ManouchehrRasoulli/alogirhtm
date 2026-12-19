package day8

import (
	"slices"
)

func Password(seed []byte, step, psi, psl int) []byte {
	if step == psi {
		return seed[:psl]
	}

	idx := make([]byte, step)
	copy(idx, seed[:step])
	slices.Reverse(idx)
	seed = append(seed, idx...)
	seed = seed[1:]
	return Password(seed, step+1, psi, psl)
}
