package main

import (
	"adventofcode/utils/files"
	"bytes"
	"fmt"
	"os"
)

// all indexes 1-based
// s = length of seed
// n = step
// L(n) = length of string at step n = s + n(n+1)/2
//
// For given location i, we can find step n that produced it:
//
// L(n - 1) < i <= L(n)
//
// i <= s + n(n + 1) / 2
// i - s <= n(n + 1) / 2
// 2(i - s) <= n^2 + n
// 0 <= n^2 + n - 2(i - s)
// n = ceil(-1 + sqrt(1 + 8(i - s)) / 2a)
//
// Find the source location of a location in the extension added at step n:
//
// Let us define some terms:
// At step n, the expanded string S[n] is composed of the previous expansion S[n - 1]
// and an extension, E[n] of size n.
//
// | S[n - 1] || E[n] |
// PPPPPPPPPPPPEEEE....
//
// E[n] 	= extension at step n
// j	= local index of E[n], 1 <= j <= n
// E[n](j) = global index of local index j in E[n]
// P[n](j) = global source index of S[n - 1] corresponding to E[n](j)
// S[n] 	= expanded string at step n
//
//
// P[n](1) = n + (n - 1)
// P[n](2) = n + (n - 2)
//
// so:
//
// (1)    P[n](j) = 2n - j
//
// Convert local j to global i:
//
// First location of E (E[n](1)) occurs at global L(n - 1) + 1,
// second at L(n - 1) + 2, etc., so:
//
// (2)    E[n](j) = L(n - 1) + j
//
// Let i = E[n](j).
//
// Solve for j:
//        i = L(n - 1) + j
//
// (3)    j = i - L(n - 1)
//
// Let i' be the global source location corresponding to i.
//
// Substitute (3) into (1):
//
// i' = P[n](j) = 2n - j
//              = 2n - (i - L(n - 1))
// 	     = 2n - i + L(n - 1)
//
// (4)    i' = 2n + L(n - 1) - i
//
// So S[n](i) = S[n - 1](i').
//
// Given i, we can track back through steps until we reach the seed.
//
// seed_ind(i) = i    	      	   	    , 1 <= i <= s
// seed_ind(2n + L(n - 1) - i)   , i > s

func findOriginStep(seed []byte, index int) int { // Replace
	var i int
	size := len(seed)
	for i = 1; size < index; i++ {
		size += i
	}
	return i - 1
}

func solve(seed []byte, pStart, pLen int) []byte {
	var res []byte
	for i := pStart; i < pStart+pLen; i++ {
		pos := i
		for pos > len(seed) {
			step := findOriginStep(seed, pos)
			previousSize := len(seed) + step*(step-1)/2
			pos = 2*step + previousSize - pos
		}
		res = append(res, seed[pos-1])
	}
	fmt.Println(len(res))
	return res
}

func main() {
	data := bytes.TrimSpace(files.ReadFile(os.Args[1]))
	lines := bytes.Split(data, []byte("\n"))
	var seed string
	var pStart, pLen int
	fmt.Sscanf(string(lines[0]), "Seed: %s", &seed)
	fmt.Sscanf(string(lines[1]), "Password start: %d", &pStart)
	fmt.Sscanf(string(lines[2]), "Password length: %d", &pLen)
	pStart += 100000000000000
	fmt.Println(string(solve([]byte(seed), pStart, pLen)))
}
