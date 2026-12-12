package day5

import (
	"strconv"
)

func ExecuteInstructions(instructions []Instruction) string {
	var (
		val = "0"
	)

	for _, i := range instructions {
		val = i.Execute(val)
	}

	return val
}

func Permutations(instructions []Instruction) <-chan []Instruction {
	var (
		out = make(chan []Instruction, 10)
	)

	go func() {
		defer close(out)
		var backtrack func([]Instruction)
		backtrack = func(curr []Instruction) {
			if len(curr) == 3 {
				out <- append([]Instruction{}, curr...)
				return
			}
			for i := 0; i < len(instructions); i++ {
				next := append(append([]Instruction{}, curr...), instructions[i])
				backtrack(next)
			}
		}
		backtrack(nil)
	}()

	return out
}

func Calculate(instructions []Instruction) int {
	var (
		seen  = make(map[string]struct{})
		total = 0
	)

	pr := Permutations(instructions)
	for p := range pr {
		for i := 1; i < 4; i++ {
			ex := ExecuteInstructions(p[:i])
			if _, ok := seen[ex]; !ok {
				seen[ex] = struct{}{}
				exi, _ := strconv.Atoi(ex)
				total += exi
			}
		}
	}

	return total
}

func CalculateAll(instructions []Instruction) int {
	var (
		seen  = map[string]struct{}{"0": {}}
		queue = []string{"0"}
		total = 0
	)

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, inst := range instructions {
			next := inst.Execute(curr)
			if _, ok := seen[next]; ok {
				continue
			}
			seen[next] = struct{}{}
			queue = append(queue, next)
			n, _ := strconv.Atoi(next)
			total += n
		}
	}

	return total
}
