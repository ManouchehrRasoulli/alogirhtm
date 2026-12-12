package day5

func Combinations(instructions []Instruction) map[string][][]int {
	results := make(map[string][][]int)

	var generate func(start, depth int, input string, path []int)

	generate = func(start, depth int, input string, path []int) {
		if depth == 3 {
			return
		}

		for i := start; i < len(instructions); i++ {
			next := instructions[i].Execute(input)
			nextPath := append(path, i)

			results[next] = append(results[next], nextPath)

			generate(i, depth+1, next, nextPath)
		}
	}

	generate(0, 0, "0", nil)

	return results
}
