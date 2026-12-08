package main

import (
	"adventofcode/utils/files"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
)

func parseLines(lines []string) map[string][]string {
	nodes := make(map[string][]string)
	for _, line := range lines {
		parts := strings.FieldsFunc(line, func(r rune) bool {
			return r == ',' || r == '-'
		})
		for _, p := range parts[1:] {
			nodes[parts[0]] = append(nodes[parts[0]], p)
			nodes[p] = append(nodes[p], parts[0])
		}
	}
	return nodes
}

func findCorners(nodes map[string][]string) []string {
	corners := make([]string, 0, 4)
	for v, edges := range nodes {
		if len(edges) == 2 {
			corners = append(corners, v)
		}
	}
	return corners
}

func bfs(nodes map[string][]string, from string, to string) []string {
	parents := map[string]string{from: from}
	queue := []string{from}
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		if curr == to {
			path := []string{curr}
			for curr != from {
				curr = parents[curr]
				path = append(path, curr)
			}
			slices.Reverse(path)
			return path
		}

		for _, next := range nodes[curr] {
			if _, visited := parents[next]; visited {
				continue
			}
			parents[next] = curr
			queue = append(queue, next)
		}
	}
	return nil
}

func findBelow(nodes map[string][]string, added map[string]struct{}, target string) string {
	for _, e := range(nodes[target]) {
		if _, found := added[e]; !found {
			return e
		}
	}
	panic("WTF (findBelow)")
}

func buildGrid(nodes map[string][]string) [][]string {
	size := int(math.Sqrt(float64(len(nodes))))
	if size*size != len(nodes) {
		panic("Map isn't square")
	}
	grid := make([][]string, size)
	for i := range(grid) {
		grid[i] = make([]string, size)
	}
	corners := findCorners(nodes)
	var tl, tr string
	tl = corners[0]
	if len(bfs(nodes, tl, corners[1])) <= len(bfs(nodes, tl, corners[2])) {
		tr = corners[1]
	} else {
		tr = corners[2]
	}
	added := make(map[string]struct{})
	for i, n := range bfs(nodes, tl, tr) {
		added[n] = struct{}{}
		grid[0][i] = n
	}
	row := 1
	for len(added) < len(nodes) {
		l := findBelow(nodes, added, grid[row-1][0])
		r := findBelow(nodes, added, grid[row-1][size-1])
		for i, n := range bfs(nodes, l, r) {
			added[n] = struct{}{}
			grid[row][i] = n
		}
		row += 1
	}
	return grid
}

func reverse(s []string) []string {
	res := make([]string, len(s))
	for i, c := range s {
		res[len(s)-i-1] = c
	}
	return res
}

func rotate(grid [][]string) [][]string {
	res := make([][]string, len(grid))
	for i := range grid {
		res[i] = make([]string, len(grid[i]))
		copy(res[i], grid[i])
	}
	for layer := 0; layer < len(grid)/2; layer++ {
		from, to := layer, len(grid)-layer-1
		for i := from; i < to; i++ {
			offset := i - from
			top := res[from][i]
			res[from][i] = res[to-offset][from]
			res[to-offset][from] = res[to][to-offset]
			res[to][to-offset] = res[i][to]
			res[i][to] = top
		}
	}
	return res
}

func flip(grid [][]string) [][]string {
	res := make([][]string, len(grid))
	for i := range grid {
		res[i] = reverse(grid[i])
	}
	return res
}

func findCoords(grid [][]string, target string) (int, int) {
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid); x++ {
			if grid[y][x] == target {
				return x, y
			}
		}
	}
	panic("WTF (findCoords)")
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func checkGrid(grid [][]string) (bool, int, int) {
	x1, y1 := findCoords(grid, "1") // 47,30
	dx1, dy1 := x1 - 47, y1 - 30

	x2, y2 := findCoords(grid, "2") // 29,59
	dx2, dy2 := x2 - 29, y2 - 59

	x3, y3 := findCoords(grid, "3") // 56,35
	dx3, dy3 := x3 - 56, y3 - 35

	if dx1 == dx2 && dx2 == dx3 && dy1 == dy2 && dy2 == dy3 {
		x, y := findCoords(grid, "2026")
		return true, abs(dx1 - x), abs(dy1 - y)
	}
	return false, -1, -1
}

func solve(lines []string) (int, int) {
	nodes := parseLines(lines)
	grid := buildGrid(nodes)

	for i := 0; i < 4; i++ {
		if found, x, y := checkGrid(grid); found {
			return x, y
		}
		grid = flip(grid)
		if found, x, y := checkGrid(grid); found {
			return x, y
		}
		grid = flip(grid)
		grid = rotate(grid)
	}
	panic("WTF (solve)")
}

func main() {
	data := strings.TrimRight(string(files.ReadFile(os.Args[1])), "\n")
	lines := strings.Split(data, "\n")
	fmt.Println(solve(lines))
}
