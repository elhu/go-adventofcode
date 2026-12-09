package main

import (
	"adventofcode/utils/files"
	"adventofcode/utils/sets"
	"bytes"
	"fmt"
	"os"
	"slices"
)

var costs = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func computeCost(lines [][]byte) int {
	var res int
	for i, line := range lines[1:] {
		for j, char := range line[1:] {
			if c, f := costs[char]; f {
				res += (1 + i + 1000*j) * c
			}
		}
	}
	return res
}

func traceChecker(c byte, invalid, toRemove []byte, options *sets.Set[byte]) {
	if slices.Contains(invalid, c) {
		for _, r := range toRemove {
			options.Remove(r)
		}
	}
}

func fix(lines [][]byte) bool {
	fixed := false
	for i := 1; i < len(lines)-1; i++ {
		for j := 1; j < len(lines[i])-1; j++ {
			if lines[i][j] != '.' {
				continue
			}
			options := sets.NewFromSlice([]byte("|-F7LJ"))
			// Left
			traceChecker(lines[i][j-1], []byte("#|7J"), []byte("-7J"), options)
			traceChecker(lines[i][j-1], []byte("-FL"), []byte("|FL"), options)

			// Right
			traceChecker(lines[i][j+1], []byte("#|FL"), []byte("-FL"), options)
			traceChecker(lines[i][j+1], []byte("-7J"), []byte("|7J"), options)

			// Down
			traceChecker(lines[i+1][j], []byte("#-F7"), []byte("|F7"), options)
			traceChecker(lines[i+1][j], []byte("|LJ"), []byte("-LJ"), options)

			// Up
			traceChecker(lines[i-1][j], []byte("#-LJ"), []byte("|LJ"), options)
			traceChecker(lines[i-1][j], []byte("|F7"), []byte("-F7"), options)

			if options.Len() == 1 {
				fixed = true
				lines[i][j] = options.Members()[0]
			}
		}
	}
	return fixed
}

func solve(lines [][]byte) int {
	changed := true
	for changed {
		changed = fix(lines)
	}
	return computeCost(lines)
}

func wrap(lines [][]byte) [][]byte {
	var res [][]byte
	res = append(res, bytes.Repeat([]byte{'#'}, len(lines[0])+2))
	for _, l := range lines {
		s := fmt.Sprintf("#%s#", string(l))
		res = append(res, []byte(s))
	}
	res = append(res, bytes.Repeat([]byte{'#'}, len(lines[0])+2))
	return res
}

func main() {
	data := bytes.TrimSpace(files.ReadFile(os.Args[1]))
	lines := bytes.Split(data, []byte("\n"))
	fmt.Println(solve(wrap(lines)))
}
