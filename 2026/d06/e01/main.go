package main

import (
	"adventofcode/utils/files"
	"fmt"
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

func solve(lines []string) string {
	nodes := parseLines(lines)
	for len(nodes) > 1 {
		edges := []string{}
		for v, e := range nodes {
			if len(e) <= 3 { // v is on the edge
				edges = append(edges, v)
			}
		}
		for _, v := range edges {
			for _, n := range nodes[v] {
				nodes[n] = slices.DeleteFunc(nodes[n], func(elem string) bool { return elem == v }) // Delete connections to v
			}
			delete(nodes, v) // Delete v itself
		}
	}
	for n := range nodes {
		return n
	}
	panic("WTF")
}

func main() {
	data := strings.TrimRight(string(files.ReadFile(os.Args[1])), "\n")
	lines := strings.Split(data, "\n")
	fmt.Println(solve(lines))
}
