package main

import (
	"adventofcode/utils/files"
	"fmt"
	"os"
	"strings"
)

type Computer struct {
	acc int
}
type Instruction func(*Computer)
type Condition func(*Computer) bool

func adder(a int, fn Condition) func(*Computer) {
	return func(c *Computer) {
		if fn(c) {
			c.acc += a
		}
	}
}

func subber(a int, fn Condition) func(*Computer) {
	return func(c *Computer) {
		if fn(c) {
			c.acc = a - c.acc
		}
	}
}

func solve(instructions []Instruction) int {
	c := Computer{acc: 2026}
	for _, inst := range instructions {
		inst(&c)
	}
	return c.acc
}

func main() {
	data := strings.TrimSpace(string(files.ReadFile(os.Args[1])))
	lines := strings.Split(data, "\n")
	var instructions []Instruction
	for _, l := range lines {
		var instruction Instruction
		var a, y int
		var c byte
		cond := func(*Computer) bool { return true }
		if strings.Contains(l, " - acc") {
			if strings.Contains(l, " if ") {
				fmt.Sscanf(l, "acc = %d - acc if acc %c %d", &a, &c, &y)
				if c == '>' {
					cond = func(c *Computer) bool { return c.acc > y }
				} else {
					cond = func(c *Computer) bool { return c.acc < y }
				}
			} else {
				fmt.Sscanf(l, "acc = %d - acc", &a)
			}
			instruction = subber(a, cond)
		} else {
			if strings.Contains(l, " if ") {
				fmt.Sscanf(l, "acc = acc + %d if acc %c %d", &a, &c, &y)
				if c == '>' {
					cond = func(c *Computer) bool { return c.acc > y }
				} else {
					cond = func(c *Computer) bool { return c.acc < y }
				}
			} else {
				fmt.Sscanf(l, "acc = acc + %d", &a)
			}
			instruction = adder(a, cond)
		}
		instructions = append(instructions, instruction)
	}
	fmt.Println(solve(instructions))
}
