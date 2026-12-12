package day5

import "testing"

func TestExecuteSamplePart1(t *testing.T) {
	instructions := Parse(sample)
	val := ExecuteInstructions(instructions)
	t.Log(val) //4268
}
