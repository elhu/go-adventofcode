package main

import (
	"adventofcode/utils/files"
	"bytes"
	"fmt"
	"os"
)

func findSquares(lines [][]byte, i, j int) int {
	res := 0
	for y := 1; i+y < len(lines) && j+y < len(lines[i]); y++ {
		if lines[i+y][j] == '#' && lines[i+y][j+y] == '#' && lines[i][j+y] == '#' {
			res++
		}
	}
	return res
}

func solve(lines [][]byte) int {
	res := 0
	for i := range lines {
		for j := range lines[i] {
			if lines[i][j] == '#' {
				res += findSquares(lines, i, j)
			}
		}
	}
	return res
}

func main() {
	data := bytes.TrimRight(files.ReadFile(os.Args[1]), "\n")
	lines := bytes.Split(data, []byte("\n"))
	fmt.Println(solve(lines))
}
