package day2

func Execute(program string) int {
	var (
		pc       int
		cp       = Red
		distance int
	)

	for pc < len(program) {
		pb := program[pc]
		distance += Distance(cp, pb)
		cp = pb
		pc++
	}

	return distance
}
