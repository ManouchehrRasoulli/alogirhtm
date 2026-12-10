package day2

const (
	Red    byte = 'r'
	Orange      = 'o'
	Yellow      = 'y'
	Green       = 'g'
	Blue        = 'b'
	Violet      = 'v'
)

var pointIndex = map[byte]int{
	Red:    0,
	Orange: 1,
	Yellow: 2,
	Green:  3,
	Blue:   4,
	Violet: 5,
}

func Distance(a, b byte) int {
	var (
		aIndex = pointIndex[a]
		bIndex = pointIndex[b]
	)

	if aIndex == bIndex {
		return len(pointIndex)
	}

	if aIndex < bIndex {
		return bIndex - aIndex
	}

	return len(pointIndex) - (aIndex - bIndex)
}

func NexBestChoice(a byte, others []byte) (byte, int) {
	var (
		distance = 0
		other    byte
	)

	for _, b := range others {
		ds := Distance(a, b)
		if ds > distance {
			distance = ds
			other = b
		}
	}

	return other, distance
}
