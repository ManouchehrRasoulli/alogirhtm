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

func LongPassword(seed []byte, start, length int64) []byte {
	const offset int64 = 100000000000000

	start += offset
	end := start + length - 1

	// Find the number of required operations.
	operations := int64(1)

	for int64(len(seed))+operations*(operations-1)/2 <= end {
		operations++
	}

	result := make([]byte, int(length))

	for i := range result {
		result[i] = charAt(seed, operations, start+int64(i))
	}

	return result
}

func charAt(seed []byte, operations, pos int64) byte {
	length := int64(len(seed)) + operations*(operations-1)/2

	for k := operations; k > 0; k-- {
		previousLength := length - (k - 1)

		if pos < previousLength-1 {
			pos++
		} else {
			pos = k - 1 - (pos - (previousLength - 1))
		}

		length = previousLength
	}

	return seed[int(pos)]
}
