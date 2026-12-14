package main

import (
	"adventofcode/utils/coords/coords2d"
	"adventofcode/utils/files"
	"container/heap"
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

const TARGET = 'S'

type State []coords2d.Coords2d

func toKey(s State) string {
	key := make([]byte, 2*len(s))
	for i, c := range s {
		key[2*i] = byte(c.X)
		key[2*i+1] = byte(c.Y)
	}
	return string(key)
}

func move(region []string, state State, vec coords2d.Coords2d) State {
	next := make(State, len(state))

	for i, robot := range state {
		c := coords2d.Add(robot, vec)
		if region[c.Y][c.X] == '#' {
			next[i] = robot
		} else {
			next[i] = c
		}
	}
	return next
}

func isSolved(region []string, state State) bool {
	for _, robot := range state {
		if region[robot.Y][robot.X] != TARGET {
			return false
		}
	}
	return true
}

func computeDistances(region []string) map[coords2d.Coords2d]int {
	distances := make(map[coords2d.Coords2d]int)
	queue := findCells(region, TARGET)

	for _, c := range queue {
		distances[c] = 0
	}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, nv := range neighborsVec {
			next := coords2d.Add(curr, nv)
			if region[next.Y][next.X] == '#' {
				continue
			}
			if _, ok := distances[next]; ok {
				continue
			}
			distances[next] = distances[curr] + 1
			queue = append(queue, next)
		}
	}

	return distances
}

func heuristic(state State, distances map[coords2d.Coords2d]int) int {
	h := 0
	for _, robot := range state {
		h = max(h, distances[robot])
	}
	return h
}

type Node struct {
	state    State
	depth    int
	priority int
}

type PriorityQueue []Node

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	if pq[i].priority == pq[j].priority {
		return pq[i].depth > pq[j].depth
	}
	return pq[i].priority < pq[j].priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x any) {
	*pq = append(*pq, x.(Node))
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = Node{}
	*pq = old[:n-1]
	return item
}

func astar(region []string, start State) int {
	distances := computeDistances(region)

	queue := &PriorityQueue{}
	heap.Init(queue)

	heap.Push(queue, Node{
		state:    start,
		depth:    0,
		priority: heuristic(start, distances),
	})

	costs := make(map[string]int)
	costs[toKey(start)] = 0

	for queue.Len() > 0 {
		curr := heap.Pop(queue).(Node)

		// Ignore outdated queue entries.
		if curr.depth > costs[toKey(curr.state)] {
			continue
		}

		if isSolved(region, curr.state) {
			return curr.depth
		}

		for _, nv := range neighborsVec {
			next := move(region, curr.state, nv)
			key := toKey(next)
			depth := curr.depth + 1

			if cost, ok := costs[key]; ok && cost <= depth {
				continue
			}

			costs[key] = depth

			heap.Push(queue, Node{
				state:    next,
				depth:    depth,
				priority: depth + heuristic(next, distances),
			})
		}
	}

	panic("No solution found")
}

func solveRegion(region []string) int {
	robots := findCells(region, '@')
	return astar(region, robots)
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
