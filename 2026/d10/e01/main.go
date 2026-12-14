package main

import (
	"adventofcode/utils/coords/coords2d"
	"adventofcode/utils/files"
	"adventofcode/utils/sets"
	"fmt"
	"os"
	"strings"
)

func findCells(region []string, c rune) []coords2d.Coords2d {
	var res []coords2d.Coords2d
	for i, l := range region {
		for j, char := range l {
			if char == c {
				res = append(res, coords2d.Coords2d{X: j, Y: i})
			}
		}
	}
	return res
}

var neighborsVec = []coords2d.Coords2d{
	coords2d.Coords2d{X: -1, Y: 0},
	coords2d.Coords2d{X: 1, Y: 0},
	coords2d.Coords2d{X: 0, Y: -1},
	coords2d.Coords2d{X: 0, Y: 1},
}

func bfs(region []string, start coords2d.Coords2d, target byte) int {
	queue := []coords2d.Coords2d{start}
	var nextQueue []coords2d.Coords2d
	var curr coords2d.Coords2d
	visited := sets.New[coords2d.Coords2d]()
	depth := 0
	for len(queue) > 0 {
		curr, queue = queue[0], queue[1:]
		visited.Add(curr)

		for _, nv := range neighborsVec {
			c := coords2d.Add(curr, nv)
			if visited.HasMember(c) {
				continue
			}

			if region[c.Y][c.X] == target {
				return depth + 1
			}
			if region[c.Y][c.X] == '.' {
				visited.Add(c)
				nextQueue = append(nextQueue, c)
			}
		}
		if len(queue) == 0 {
			depth += 1
			queue = nextQueue
			nextQueue = make([]coords2d.Coords2d, 0)
		}
	}
	panic(fmt.Sprintf("Shelter not found after depth %d", depth))
}

func solveRegion(region []string) int {
	robots := findCells(region, '@')
	res := 0
	for _, r := range robots {
		res += bfs(region, r, 'S')
	}
	return res
}

func solve(regions [][]string) int {
	res := 1
	for _, r := range regions {
		res *= solveRegion(r)
	}
	return res
}

func main() {
	data := strings.TrimSpace(string(files.ReadFile(os.Args[1])))
	parts := strings.Split(data, "\n\n")
	var regions [][]string
	for _, p := range parts {
		regions = append(regions, strings.Split(p, "\n"))
	}
	fmt.Println(solve(regions))
}
