package day8

import "slices"

func Password(seed []byte, step, psi, psl int) []byte {
	if step == 0 {
		step = 1
	}

	if len(seed) > psi+psl {
		return seed[psi-1 : psi+psl-1]
	}

	idx := make([]byte, step)
	copy(idx, seed[step-1:2*step-1])
	slices.Reverse(idx)
	return Password(append(seed, idx...), step+1, psi, psl)
}
