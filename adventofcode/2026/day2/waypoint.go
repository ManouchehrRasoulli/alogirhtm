package day2

type Waypoint rune

const (
	Red    Waypoint = 'r'
	Orange          = 'o'
	Yellow          = 'y'
	Green           = 'g'
	Blue            = 'b'
	Violet          = 'v'
)

var pointIndex = map[Waypoint]int{
	Red:    0,
	Orange: 1,
	Yellow: 2,
	Green:  3,
	Blue:   4,
	Violet: 5,
}

func Distance(a, b Waypoint) int {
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
