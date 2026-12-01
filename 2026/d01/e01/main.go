package main

import (
	"adventofcode/utils/files"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func solve(lines []int) int {
	res := make(map[int]int)
	for _, l := range lines {
		res[l] += 1
	}
	s := make([][2]int, 0, len(res))
	for k, v := range res {
		s = append(s, [2]int{k, v})
	}
	sort.Slice(s, func(i, j int) bool {
		return s[i][1] > s[j][1]
	})
	return s[0][0] * s[1][0] * s[2][0]
}

func main() {
	data := strings.TrimRight(string(files.ReadFile(os.Args[1])), "\n")
	lines := strings.Split(data, "\n")
	var ids []int
	for _, l := range lines {
		id, err := strconv.Atoi(l)
		if err != nil {
			panic(err)
		}
		ids = append(ids, id)
	}
	fmt.Println(solve(ids))
}
