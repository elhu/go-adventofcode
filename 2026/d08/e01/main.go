package main

import (
	"adventofcode/utils/files"
	"bytes"
	"fmt"
	"os"
)

func solve(seed []byte, pStart, pLen int) []byte {
	for i := 0; len(seed) < pStart+pLen; i++ {
		for k := i; k >= 0; k-- {
			seed = append(seed, seed[i+k])
		}
	}
	fmt.Printf("%s\n", seed)
	return seed[pStart-1 : pStart+pLen-1]
}

func main() {
	data := bytes.TrimSpace(files.ReadFile(os.Args[1]))
	lines := bytes.Split(data, []byte("\n"))
	var seed string
	var pStart, pLen int
	fmt.Sscanf(string(lines[0]), "Seed: %s", &seed)
	fmt.Sscanf(string(lines[1]), "Password start: %d", &pStart)
	fmt.Sscanf(string(lines[2]), "Password length: %d", &pLen)

	fmt.Println(string(solve([]byte(seed), pStart, pLen)))
}
