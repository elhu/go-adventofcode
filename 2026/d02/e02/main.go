package main

import (
	"adventofcode/utils/files"
	"bytes"
	"fmt"
	"os"
	"strings"
)

var order = []byte("roygbvroygbv")

func bestDistance(curr byte, keys map[byte]int) (byte, int) {
	idx := bytes.IndexByte(order, curr)
	next := order[idx+1:]
	var c byte
	var d int
	for k, v := range keys {
		if v == 0 {
			continue
		}
		dist := bytes.IndexByte(next, k)
		if dist > d {
			c = k
			d = dist
		}
	}
	return c, d + 1
}

func solve(path string) int {
	dist := 0
	keys := make(map[byte]int)
	for _, p := range []byte(path) {
		keys[p] += 1
	}
	curr := byte('r')
	for i := 0; i < len(path); i++ {
		if keys[curr] > 0 {
			dist += 6
		} else {
			c, d := bestDistance(curr, keys)
			curr = c
			dist += d
		}
		keys[curr] -= 1
	}
	return dist
}

func main() {
	data := strings.TrimRight(string(files.ReadFile(os.Args[1])), "\n")
	fmt.Println(solve(data))
}
