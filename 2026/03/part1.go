package main

type location struct {
	x int
	y int
}

func toGrid(input []string) (result map[location]string, length int) {
	r := make(map[location]string)

	for row := range input {
		for col, char := range input[row] {
			if string(char) != "." {
				r[location{x: row, y: col}] = string(char)
			}
		}
	}

	return r, len(input)
}

func Part1(input []string) int {
	var sum int

	grid, length := toGrid(input)

	// for each key check if it could be top left corner
	for key := range grid {
		// start going along the x axis
		for x := key.x + 1; x < length; x++ {
			// skip if no tree
			if _, ok := grid[location{x: x, y: key.y}]; !ok {
				continue
			}

			// found a tree, note distance
			distance := x - key.x

			// if theres not a tree with the same distance in the y axis from original x,
			// it can be ignored.
			if _, ok := grid[location{x: key.x, y: key.y + distance}]; !ok {
				continue
			}

			// bottom right must also exist.
			if _, ok := grid[location{x: x, y: key.y + distance}]; !ok {
				continue
			}

			// found square
			sum += 1
		}
	}

	return sum
}
