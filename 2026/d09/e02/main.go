package main

import (
	"adventofcode/utils/coords/coords2d"
	"adventofcode/utils/files"
	"bytes"
	"fmt"
	"os"
	"slices"
)

type Neighbours = []coords2d.Coords2d
type Grid [][]Neighbours

var costs = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

var moves = map[byte][]coords2d.Coords2d{
	'|': {{X: 0, Y: -1}, {X: 0, Y: 1}},
	'-': {{X: -1, Y: 0}, {X: 1, Y: 0}},
	'F': {{X: 0, Y: 1}, {X: 1, Y: 0}},
	'7': {{X: 0, Y: 1}, {X: -1, Y: 0}},
	'L': {{X: 0, Y: -1}, {X: 1, Y: 0}},
	'J': {{X: 0, Y: -1}, {X: -1, Y: 0}},
	'.': {{X: 0, Y: -1}, {X: 0, Y: 1}, {X: -1, Y: 0}, {X: 1, Y: 0}},
}

func getShape(pos coords2d.Coords2d, neighbours Neighbours) byte {
	if len(neighbours) == 0 {
		return '#'
	}
	if len(neighbours) != 2 {
		return '.'
	}

	for shape, directions := range moves {
		if len(directions) != 2 {
			continue
		}

		first := coords2d.Add(pos, directions[0])
		second := coords2d.Add(pos, directions[1])

		if slices.Contains(neighbours, first) &&
			slices.Contains(neighbours, second) {
			return shape
		}
	}

	panic(fmt.Sprintf("Invalid neighbours at %v", pos))
}

func computeCost(grid Grid) int {
	var res int
	for i := 1; i < len(grid)-1; i++ {
		for j := 1; j < len(grid[i])-1; j++ {
			pos := coords2d.Coords2d{X: j, Y: i}
			shape := getShape(pos, grid[i][j])

			if cost, found := costs[shape]; found {
				res += (i + 1000*(j-1)) * cost
			}
		}
	}
	return res
}

func removeNeighbour(grid Grid, pos, neighbour coords2d.Coords2d) {
	grid[pos.Y][pos.X] = slices.DeleteFunc(
		grid[pos.Y][pos.X],
		func(candidate coords2d.Coords2d) bool {
			return candidate == neighbour
		},
	)
}

func removeInvalidNeighbours(grid Grid, pos coords2d.Coords2d) {
	grid[pos.Y][pos.X] = slices.DeleteFunc(
		grid[pos.Y][pos.X],
		func(neighbour coords2d.Coords2d) bool {
			return !slices.Contains(
				grid[neighbour.Y][neighbour.X], pos,
			)
		},
	)
}

func getMandatoryNeighbours(grid Grid, pos coords2d.Coords2d) Neighbours {
	var res Neighbours

	for _, neighbour := range grid[pos.Y][pos.X] {
		neighbourConnections := grid[neighbour.Y][neighbour.X]

		if len(neighbourConnections) == 2 &&
			slices.Contains(neighbourConnections, pos) {
			res = append(res, neighbour)
		}
	}

	return res
}

func nextPos(grid Grid, prev, curr coords2d.Coords2d) (coords2d.Coords2d, bool) {
	neighbours := grid[curr.Y][curr.X]

	if len(neighbours) != 2 {
		return curr, false
	}

	if neighbours[0] == prev {
		return neighbours[1], true
	}
	if neighbours[1] == prev {
		return neighbours[0], true
	}

	return curr, false
}

func followPath(grid Grid, pos, neighbour coords2d.Coords2d, totalSize int) (coords2d.Coords2d, int) {
	prev := pos
	curr := neighbour
	size := 2

	for curr != pos {
		next, found := nextPos(grid, prev, curr)
		if !found {
			return curr, size
		}

		prev, curr = curr, next

		if curr != pos {
			size++
		}

		if size > totalSize {
			panic("Invalid path")
		}
	}

	return curr, size
}

func removePrematureLoops(grid Grid, pos coords2d.Coords2d, mandatoryNeighbours Neighbours, totalSize int) {
	for _, neighbour := range mandatoryNeighbours {
		end, size := followPath(grid, pos, neighbour, totalSize)

		if end == pos {
			if size != totalSize {
				panic("Premature loop")
			}
			continue
		}

		if size == totalSize {
			continue
		}

		if end != neighbour &&
			slices.Contains(grid[pos.Y][pos.X], end) {
			removeNeighbour(grid, pos, end)
		}
	}
}

func fix(grid Grid, size int) bool {
	fixed := false

	for i := 1; i < len(grid)-1; i++ {
		for j := 1; j < len(grid[i])-1; j++ {
			pos := coords2d.Coords2d{X: j, Y: i}
			before := len(grid[i][j])

			// Skip obstructions and resolved traces.
			if before == 0 || before == 2 {
				continue
			}

			// Remove neighbours that do not connect back.
			removeInvalidNeighbours(grid, pos)

			mandatoryNeighbours := getMandatoryNeighbours(grid, pos)

			// If two neighbours are mandatory, the trace is solved.
			if len(mandatoryNeighbours) == 2 {
				grid[i][j] = mandatoryNeighbours
			} else if len(mandatoryNeighbours) > 2 {
				panic(fmt.Sprintf("Too many mandatory neighbours at %v", pos))
			} else {
				// Remove connections that would close a premature loop.
				removePrematureLoops(
					grid, pos, mandatoryNeighbours, size,
				)
			}

			if len(grid[i][j]) < 2 {
				panic(fmt.Sprintf("Not enough neighbours at %v", pos))
			}

			if len(grid[i][j]) != before {
				fixed = true
			}
		}
	}

	return fixed
}

func totalSize(grid Grid) int {
	res := 0

	for _, row := range grid {
		for _, neighbours := range row {
			if len(neighbours) != 0 {
				res++
			}
		}
	}

	return res
}

func countUnresolved(grid Grid) int {
	res := 0

	for _, row := range grid {
		for _, neighbours := range row {
			if len(neighbours) > 2 {
				res++
			}
		}
	}

	return res
}

func printGrid(grid Grid) {
	for i := 1; i < len(grid)-1; i++ {
		for j := 1; j < len(grid[i])-1; j++ {
			pos := coords2d.Coords2d{X: j, Y: i}
			fmt.Printf("%c", getShape(pos, grid[i][j]))
		}
		fmt.Println()
	}
}

func validate(grid Grid, size int) bool {
	for i := 1; i < len(grid)-1; i++ {
		for j := 1; j < len(grid[i])-1; j++ {
			neighbours := grid[i][j]

			if len(neighbours) == 0 {
				continue
			}
			if len(neighbours) != 2 {
				return false
			}

			pos := coords2d.Coords2d{X: j, Y: i}

			for _, neighbour := range neighbours {
				if !slices.Contains(grid[neighbour.Y][neighbour.X], pos) {
					return false
				}
			}
		}
	}

	// Follow the circuit from any trace.
	for i := 1; i < len(grid)-1; i++ {
		for j := 1; j < len(grid[i])-1; j++ {
			if len(grid[i][j]) != 2 {
				continue
			}

			pos := coords2d.Coords2d{X: j, Y: i}
			end, pathSize := followPath(grid, pos, grid[i][j][0], size)

			return end == pos && pathSize == size
		}
	}

	return false
}

func solve(grid Grid) int {
	size := totalSize(grid)

	printGrid(grid)
	fmt.Println("--")

	for fix(grid, size) {
	}

	printGrid(grid)

	unresolved := countUnresolved(grid)
	fmt.Printf("Unresolved: %d / %d\n", unresolved, size)

	if unresolved == 0 && !validate(grid, size) {
		panic("Invalid circuit")
	}

	return computeCost(grid)
}

func wrap(lines [][]byte) Grid {
	res := make(Grid, len(lines)+2)

	for i := range res {
		res[i] = make([]Neighbours, len(lines[0])+2)
	}

	for i, line := range lines {
		for j, shape := range line {
			pos := coords2d.Coords2d{X: j + 1, Y: i + 1}

			for _, direction := range moves[shape] {
				neighbour := coords2d.Add(pos, direction)
				res[pos.Y][pos.X] = append(
					res[pos.Y][pos.X], neighbour,
				)
			}
		}
	}

	// Remove connections to obstructions, padding and
	// neighbours that cannot connect back.
	for i := 1; i < len(res)-1; i++ {
		for j := 1; j < len(res[i])-1; j++ {
			if lines[i-1][j-1] == '#' {
				continue
			}

			removeInvalidNeighbours(
				res, coords2d.Coords2d{X: j, Y: i},
			)

			if len(res[i][j]) < 2 {
				panic(fmt.Sprintf("Invalid trace at (%d, %d)", j, i))
			}
		}
	}

	return res
}

func main() {
	data := bytes.TrimSpace(files.ReadFile(os.Args[1]))
	lines := bytes.Split(data, []byte("\n"))
	fmt.Println(solve(wrap(lines)))
}
