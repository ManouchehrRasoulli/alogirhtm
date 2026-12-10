package day3

import "strings"

func Squares(forest string) int {
	var (
		grid  = strings.Split(forest, "\n")
		count = 0
	)

	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[r]); c++ {
			if grid[r][c] != '#' {
				continue
			}

			for d := 1; r+d < len(grid) && c+d < len(grid[r]); d++ {
				if grid[r][c+d] == '#' &&
					grid[r+d][c] == '#' &&
					grid[r+d][c+d] == '#' {
					count++
				}
			}
		}
	}

	return count
}
