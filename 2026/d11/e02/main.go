package main

import (
	"adventofcode/utils/files"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strings"
)

type Computer struct {
	acc int
}

type Instruction struct {
	op        byte
	operand   int
	cond      byte
	threshold int
}

type Range struct {
	lo, hi int
}

func (r Range) Add(x int) Range {
	return Range{r.lo + x, r.hi + x}
}

func (r Range) Subtract(x int) Range {
	return Range{x - r.hi, x - r.lo}
}

func (r Range) Intersect(o Range) Range {
	return Range{max(r.lo, o.lo), min(r.hi, o.hi)}
}

func (r Range) Empty() bool {
	return r.lo > r.hi
}

func (r Range) Size() int {
	return r.hi - r.lo + 1
}

func reverse(i Instruction, r Range) []Range {
	var executed Range
	if i.op == '+' {
		executed = r.Add(-i.operand)
	} else {
		executed = r.Subtract(i.operand)
	}

	if i.cond == 0 {
		return []Range{executed}
	}

	skipped := r
	if i.cond == '<' {
		executed.hi = min(executed.hi, i.threshold-1)
		skipped.lo = max(skipped.lo, i.threshold)
	} else if i.cond == '>' {
		executed.lo = max(executed.lo, i.threshold+1)
		skipped.hi = min(skipped.hi, i.threshold)
	}
	return []Range{executed, skipped}
}

func mergeRanges(ranges []Range) []Range {
	slices.SortFunc(ranges, func(a, b Range) int {
		return cmp.Compare(a.lo, b.lo)
	})

	var merged []Range

	for _, r := range ranges {
		if r.Empty() {
			continue
		}

		n := len(merged)
		if n > 0 && r.lo <= merged[n-1].hi+1 {
			merged[n-1].hi = max(merged[n-1].hi, r.hi)
		} else {
			merged = append(merged, r)
		}
	}

	return merged
}

func solve(instructions []Instruction) int {
	ranges := []Range{{lo: 2026, hi: 2026}}
	for i := len(instructions) - 1; i >= 0; i-- {
		var next []Range
		for _, r := range ranges {
			next = append(next, reverse(instructions[i], r)...)
		}
		ranges = mergeRanges(next)
	}
	res := 0
	for _, r := range ranges {
		res += r.Size()
	}
	return res
}

func main() {
	data := strings.TrimSpace(string(files.ReadFile(os.Args[1])))
	lines := strings.Split(data, "\n")
	var instructions []Instruction
	for _, l := range lines {
		var instruction Instruction
		var a, y int
		var op, c byte
		if strings.Contains(l, " - acc") {
			if strings.Contains(l, " if ") {
				fmt.Sscanf(l, "acc = %d - acc if acc %c %d", &a, &c, &y)
			} else {
				fmt.Sscanf(l, "acc = %d - acc", &a)
			}
			op = '-'
		} else {
			if strings.Contains(l, " if ") {
				fmt.Sscanf(l, "acc = acc + %d if acc %c %d", &a, &c, &y)
			} else {
				fmt.Sscanf(l, "acc = acc + %d", &a)
			}
			op = '+'
		}
		instruction = Instruction{op: op, operand: a, cond: c, threshold: y}
		instructions = append(instructions, instruction)
	}
	fmt.Println(solve(instructions))
}
