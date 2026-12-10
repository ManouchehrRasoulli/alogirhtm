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

func ExecuteReordered(program string) int {
	var (
		cp       = Red
		distance int
		pci      = make(map[byte]int)
		keys     = func(pci map[byte]int) []byte {
			var b []byte
			for k, v := range pci {
				if v == 0 {
					continue
				}
				b = append(b, k)
			}
			return b
		}
	)

	for _, p := range program {
		pci[byte(p)]++
	}

	for {
		other := keys(pci)
		if len(other) == 0 {
			break
		}

		bs, ds := NexBestChoice(cp, other)
		cp = bs
		distance += ds
		pci[cp]--
	}

	return distance
}
