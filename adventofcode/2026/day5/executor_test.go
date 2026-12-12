package day5

import (
	"strconv"
	"testing"
)

func TestCombinationsSamplePart1(t *testing.T) {
	instructions := Parse(sample)
	val := Combinations(instructions)
	total := 0
	for k, _ := range val {
		ki, _ := strconv.Atoi(k)
		total += ki
	}
	t.Logf("Combinations total: %d", total)
}
