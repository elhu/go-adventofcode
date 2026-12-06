package main

import (
	"fmt"
	"strconv"
	"strings"
)

// [9] [*9] [/2] [1->9] [oct] [bksp]
var sampleButtons = []func(int) int{
	func(a int) int { return a*10 + 9 },
	func(a int) int { return a * 9 },
	func(a int) int { return a / 2 },
	func(a int) int {
		val, err := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(a), "1", "9"))
		if err != nil {
			panic("wtf 1")
		}
		return val
	},
	func(a int) int {
		s := strconv.FormatInt(int64(a), 8)
		n, err := strconv.Atoi(s)
		if err != nil {
			panic("wtf 2")
		}
		return int(n)
	},
	func(a int) int { return a / 10 },
}

var buttons = []func(int) int{
	func(a int) int { return a / 3 },
	func(a int) int { return a * 5 },
	func(a int) int { return a * 8 },
	func(a int) int { return a / 10 },
	func(a int) int { return a*10 + 9 },
	func(a int) int {
		val, err := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(a), "1", "9"))
		if err != nil {
			panic("wtf 1")
		}
		return val
	},
	func(a int) int { return a*10 + 2 },
	func(a int) int {
		s := strconv.FormatInt(int64(a), 8)
		n, err := strconv.Atoi(s)
		if err != nil {
			panic("wtf 2")
		}
		return int(n)
	},
	func(a int) int {
		val, err := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(a), "0", "3"))
		if err != nil {
			panic("wtf 3")
		}
		return val
	},
}

func solve() int {
	numbers := make(map[int]struct{})
	numbers[0] = struct{}{}

	for i := 0; ; i++ {
		nextIteration := make(map[int]struct{})
		for n := range numbers {
			nextIteration[n] = struct{}{}
			for _, b := range buttons {
				a := b(n)
				if a <= 9999 {
					nextIteration[a] = struct{}{}
				}
			}
		}
		if len(nextIteration) == len(numbers) {
			res := 0
			for n := range numbers {
				res += n
			}
			return res
		}
		numbers = nextIteration
		nextIteration = make(map[int]struct{})
	}
}

func main() {
	fmt.Println(solve())
}
