package main

import (
	"adventofcode/utils/files"
	"fmt"
	"os"
	"strings"
)

const order = "roygbvroygbv"

func solve(path string) int {
	dist := 0
	curr := rune('r')
	for _, p := range path {
		startIdx := strings.Index(order, string(curr))
		endIdx := strings.Index(order[startIdx+1:], string(p))
		curr = p
		dist += endIdx + 1
	}
	return dist
}

func main() {
	data := strings.TrimRight(string(files.ReadFile(os.Args[1])), "\n")
	fmt.Println(solve(data))
}
