package day5

import "log"

func ExecuteInstructions(instructions []Instruction) string {
	var (
		val = "0"
	)

	for _, i := range instructions {
		log.Println("Execute:", i, "Got:", val)
		val = i.Execute(val)
		log.Println("Result:", val)
	}

	return val
}
