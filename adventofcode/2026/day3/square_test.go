package day3

import "testing"

func TestSquaresSample(t *testing.T) {
	var tests = []struct {
		name     string
		grid     string
		expected int
	}{
		{
			name: "dense grid 30",
			grid: `#####
#####
#####
#####
#####`,
			expected: 30,
		},
		{
			name: "dense grid 5",
			grid: `#.#.#
.....
#.#.#
.....
#.#.#`,
			expected: 5,
		},
		{
			name: "single square horizontal and vertical",
			grid: `#...#
.....
.....
.....
#...#`,
			expected: 1,
		},
		{
			name: "single square offset",
			grid: `.#..#
.....
.....
.#..#
.....`,
			expected: 1,
		},
		{
			name: "single small square",
			grid: `.....
.....
.##..
.##..
.....`,
			expected: 1,
		},
		{
			name: "single square among other trees",
			grid: `#.###
.##.#
##.##
.#.#.
.##.#`,
			expected: 1,
		},
		{
			name: "two squares with smaller squares inside",
			grid: `#..#
.##.
.##.
#..#`,
			expected: 2,
		},
		{
			name: "two squares sharing a corner",
			grid: `#...#
.....
..#.#
.....
#.#.#`,
			expected: 2,
		},
		{
			name: "two overlapping squares",
			grid: `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`,
			expected: 2,
		},
		{
			name: "two squares with additional trees",
			grid: `.##..
.##.#
.....
#.##.
..##.`,
			expected: 2,
		},
		{
			name: "empty grid",
			grid: `.....
.....
.....
.....`,
			expected: 0,
		},
		{
			name: "insufficient trees",
			grid: `#..
.#.
..#`,
			expected: 0,
		},
		{
			name:     "single tree",
			grid:     `#`,
			expected: 0,
		},
		{
			name:     "single row",
			grid:     `#####`,
			expected: 0,
		},
		{
			name: "single column",
			grid: `#
#
#
#`,
			expected: 0,
		},
		{
			name: "two by two full grid",
			grid: `##
##`,
			expected: 1,
		},
		{
			name: "three by three full grid",
			grid: `###
###
###`,
			expected: 5,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := Squares(test.grid)
			if got != test.expected {
				t.Fatalf("want %d, have %d, grid:\n%s", test.expected, got, test.grid)
			}
		})
	}
}

func TestSquaresPuzzle(t *testing.T) {
	t.Log(Squares(puzzle)) //290
}

func TestRotateSquaresSample(t *testing.T) {
	var tests = []struct {
		name     string
		grid     string
		expected int
	}{
		{
			name: "very dense",
			grid: `#######
#######
#######
#######
#######
#######
#######`,
			expected: 196,
		},
		{
			name: "sparse",
			grid: `#.###
.##.#
##.##
.#.#.
.##.#`,
			expected: 5,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := RotateSquares(test.grid)
			if got != test.expected {
				t.Fatalf("want %d, have %d, grid:\n%s", test.expected, got, test.grid)
			}
		})
	}
}

func TestRotateSquaresPuzzle(t *testing.T) {
	t.Log(RotateSquares(puzzle)) //1115
}
