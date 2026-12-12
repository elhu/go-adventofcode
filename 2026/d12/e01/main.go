package main

import (
	"adventofcode/utils/coords/coords2d"
	"adventofcode/utils/files"
	"adventofcode/utils/sets"
	"container/heap"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Room struct {
	name               string
	recursive, mundane []string
	mundanePaths       map[coords2d.Coords2d]map[coords2d.Coords2d]int
}

type Edge struct {
	to   coords2d.Coords2d
	dist int
}

// OpeningGraph maps each opening of a room to the openings reachable from it, with distances.
// Openings with no partner are absent.
type OpeningGraph map[coords2d.Coords2d][]Edge

type OpeningsKey struct {
	name  string
	depth int
}

type Workshop struct {
	rooms map[string]*Room
	size  int // size of a mundane room, also the size of a recursive pattern
	memo  map[OpeningsKey]OpeningGraph
}

type Item struct {
	node coords2d.Coords2d
	dist int
}

type PQueue []Item

func (h PQueue) Len() int           { return len(h) }
func (h PQueue) Less(i, j int) bool { return h[i].dist < h[j].dist }
func (h PQueue) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *PQueue) Push(x any)        { *h = append(*h, x.(Item)) }
func (h *PQueue) Pop() any {
	old := *h
	x := old[len(old)-1]
	*h = old[:len(old)-1]
	return x
}

func at(room []string, pos coords2d.Coords2d) byte {
	if pos.X < 0 || pos.X >= len(room[0]) || pos.Y < 0 || pos.Y >= len(room) {
		return '#'
	}
	return room[pos.Y][pos.X]
}

var NEIGHBORS = []coords2d.Coords2d{{X: -1, Y: 0}, {X: 1, Y: 0}, {X: 0, Y: -1}, {X: 0, Y: 1}}

func bfs(room []string, start, end coords2d.Coords2d) (bool, int) {
	queue := []coords2d.Coords2d{start}
	visited := sets.NewFromSlice(queue)
	dist := 0
	var nextQueue []coords2d.Coords2d

	for len(queue) > 0 {
		var curr coords2d.Coords2d

		curr, queue = queue[0], queue[1:]
		if curr == end {
			return true, dist
		}
		for _, n := range NEIGHBORS {
			p := coords2d.Add(curr, n)
			if at(room, p) == '.' && !visited.HasMember(p) {
				nextQueue = append(nextQueue, p)
				visited.Add(p)
			}
		}
		if len(queue) == 0 {
			queue = nextQueue
			nextQueue = make([]coords2d.Coords2d, 0)
			dist += 1
		}
	}
	return false, -1
}

func buildMundanePaths(room []string) map[coords2d.Coords2d]map[coords2d.Coords2d]int {
	h, w := len(room), len(room[0])
	openings := []coords2d.Coords2d{
		{X: w / 2, Y: 0},
		{X: w / 2, Y: h - 1},
		{X: 0, Y: h / 2},
		{X: w - 1, Y: h / 2},
	}
	distances := make(map[coords2d.Coords2d]map[coords2d.Coords2d]int)
	for _, o := range openings {
		distances[o] = make(map[coords2d.Coords2d]int)
	}
	for i := range openings {
		for j := i + 1; j < len(openings); j++ {
			found, dist := bfs(room, openings[i], openings[j])
			if found {
				distances[openings[i]][openings[j]] = dist
				distances[openings[j]][openings[i]] = dist
			}
		}
	}
	return distances
}

func parseRoom(parts []string) *Room {
	var room Room
	room.name = strings.Split(parts[0], "\"")[1]
	room.recursive = strings.Split(parts[1], "\n")
	room.mundane = strings.Split(parts[2], "\n")
	room.mundanePaths = buildMundanePaths(room.mundane)
	return &room
}

func pow(base, exp int) int {
	res := 1
	for i := 0; i < exp; i++ {
		res *= base
	}
	return res
}

func dijkstra(graph OpeningGraph, start coords2d.Coords2d) map[coords2d.Coords2d]int {
	dists := make(map[coords2d.Coords2d]int)
	h := &PQueue{{start, 0}}
	for h.Len() > 0 {
		curr := heap.Pop(h).(Item)
		if _, done := dists[curr.node]; done {
			continue
		}
		dists[curr.node] = curr.dist
		for _, e := range graph[curr.node] {
			if _, done := dists[e.to]; !done {
				heap.Push(h, Item{e.to, curr.dist + e.dist})
			}
		}
	}
	return dists
}

func newWorkshop(rooms map[string]*Room) *Workshop {
	return &Workshop{rooms: rooms, size: len(rooms["T"].recursive), memo: make(map[OpeningsKey]OpeningGraph)}
}

func (w *Workshop) side(depth int) int {
	return pow(w.size, depth+1)
}

func (w *Workshop) openings(name string, depth int) OpeningGraph {
	key := OpeningsKey{name, depth}
	if pg, ok := w.memo[key]; ok {
		return pg
	}
	var pg OpeningGraph
	if depth == 0 {
		pg = mundaneOpenings(w.rooms[name])
	} else {
		g := w.placeChildren(w.rooms[name], depth)
		linkNeighbors(g)
		pg = shortestPaths(g, boundaryOpenings(g, w.side(depth)))
	}
	w.memo[key] = pg
	return pg
}

func mundaneOpenings(room *Room) OpeningGraph {
	pg := make(OpeningGraph)
	for from, tos := range room.mundanePaths {
		for to, dist := range tos {
			pg[from] = append(pg[from], Edge{to, dist})
		}
	}
	return pg
}

func (w *Workshop) placeChildren(room *Room, depth int) OpeningGraph {
	childSide := w.side(depth - 1)
	g := make(OpeningGraph)
	for r, row := range room.recursive {
		for c := range row {
			offset := coords2d.Coords2d{X: c * childSide, Y: r * childSide}
			for from, edges := range w.openings(string(row[c]), depth-1) {
				f := coords2d.Add(from, offset)
				for _, e := range edges {
					g[f] = append(g[f], Edge{coords2d.Add(e.to, offset), e.dist})
				}
			}
		}
	}
	return g
}

func linkNeighbors(g OpeningGraph) {
	for p := range g {
		for _, n := range NEIGHBORS {
			q := coords2d.Add(p, n)
			if _, ok := g[q]; ok {
				g[p] = append(g[p], Edge{q, 1})
			}
		}
	}
}

func boundaryOpenings(g OpeningGraph, side int) map[coords2d.Coords2d]bool {
	boundary := make(map[coords2d.Coords2d]bool)
	for p := range g {
		if p.X == 0 || p.Y == 0 || p.X == side-1 || p.Y == side-1 {
			boundary[p] = true
		}
	}
	return boundary
}

func shortestPaths(g OpeningGraph, openings map[coords2d.Coords2d]bool) OpeningGraph {
	pg := make(OpeningGraph)
	for start := range openings {
		for node, dist := range dijkstra(g, start) {
			if node != start && openings[node] {
				pg[start] = append(pg[start], Edge{node, dist})
			}
		}
	}
	return pg
}

func solve(rooms map[string]*Room, depth int) int {
	w := newWorkshop(rooms)
	side := w.side(depth)
	best := -1
	for from, edges := range w.openings("T", depth) {
		if from.X != 0 {
			continue
		}
		for _, e := range edges {
			if e.to.X == side-1 && (best < 0 || e.dist < best) {
				best = e.dist
			}
		}
	}
	return best
}

func main() {
	data := strings.TrimRight(string(files.ReadFile(os.Args[1])), "\n")
	parts := strings.Split(data, "\n\n\n")
	rooms := make(map[string]*Room)
	for _, p := range parts {
		r := parseRoom(strings.Split(p, "\n\n"))
		rooms[r.name] = r
	}
	depth := 9
	if len(os.Args) > 2 {
		depth, _ = strconv.Atoi(os.Args[2])
	}
	fmt.Println(solve(rooms, depth))
}
