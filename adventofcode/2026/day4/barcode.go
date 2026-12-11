package day4

func RequiredInstructions(code string) int {
	var (
		compatible = func(code string, k int) bool {
			var instructions = make([]byte, k)

			for i := 0; i < len(code); i++ {
				idx := i % k
				if code[i] == '?' {
					continue
				}
				if instructions[idx] == 0 {
					instructions[idx] = code[i]
					continue
				}
				if instructions[idx] != code[i] {
					return false
				}
			}
			return true
		}
	)

	for k := 1; k <= len(code); k++ {
		if compatible(code, k) {
			return k
		}
	}

	return len(code)
}
