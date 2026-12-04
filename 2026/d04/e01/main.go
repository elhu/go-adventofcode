package main

import (
	"adventofcode/utils/files"
	"bytes"
	"fmt"
	"os"
)

func computeInstructions(line []byte) int {
    for l := 1; l <= len(line); l++ {
        pattern := bytes.Repeat([]byte("?"), l)
        valid := true

        for i, c := range line {
            if c == '?' {
                continue
            }
            p := i % l // Check pattern at equivalent position in full barcode
            if pattern[p] == '?' {
                pattern[p] = c
            } else if pattern[p] != c {
                valid = false // Multiple match needed, length is invalid
                break
            }
        }

        if valid {
            return l
        }
    }
    panic("WTF")
}

func solve(lines [][]byte) int {
	res := 0
	for _, l := range lines {
		res += computeInstructions(l)
	}
	return res
}

func main() {
	data := bytes.TrimRight(files.ReadFile(os.Args[1]), "\n")
	lines := bytes.Split(data, []byte("\n"))
	fmt.Println(solve(lines))
}
