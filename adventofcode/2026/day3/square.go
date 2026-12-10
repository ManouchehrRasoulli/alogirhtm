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

func RotateSquares(forest string) int {
	var (
		grid   = strings.Split(forest, "\n")
		trees  = make(map[Point]struct{})
		count  = 0
		points []Point
	)

	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[r]); c++ {
			if grid[r][c] == '#' {
				p := Point{X: c, Y: r}
				if _, ok := trees[p]; ok {
					continue
				}

				trees[p] = struct{}{}
				points = append(points, p)
			}
		}
	}

	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			a, b := points[i], points[j]

			dx := b.X - a.X
			dy := b.Y - a.Y

			// Rotate 90 degrees clockwise.
			c := Point{X: a.X + dy, Y: a.Y - dx}
			d := Point{X: b.X + dy, Y: b.Y - dx}

			if _, ok := trees[c]; ok {
				if _, ok := trees[d]; ok {
					count++
				}
			}

			// Rotate 90 degrees counterclockwise.
			c = Point{X: a.X - dy, Y: a.Y + dx}
			d = Point{X: b.X - dy, Y: b.Y + dx}

			if _, ok := trees[c]; ok {
				if _, ok := trees[d]; ok {
					count++
				}
			}
		}
	}

	// we already counted each square for all 4 points
	return count / 4
}
