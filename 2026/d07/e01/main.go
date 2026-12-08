package main

import (
	"adventofcode/utils/coords/coords2d"
	"adventofcode/utils/files"
	"fmt"
	"os"
	"strings"
)

type Instruction struct {
	kind               int
	found			   bool
	label              string
	pos                coords2d.Coords2d
	betweenL, betweenR string
	relVec             coords2d.Coords2d
	relAnchor          string
}

const (
	absolute = iota
	between  = iota
	relative = iota
)

func solve(instructions map[string]Instruction, target string) coords2d.Coords2d {
	inst := instructions[target]
	if inst.found {
		return inst.pos
	}

	if inst.kind == between {
		l, r := solve(instructions, inst.betweenL), solve(instructions, inst.betweenR)
		inst.pos = coords2d.Coords2d{X: (l.X + r.X) / 2, Y: (l.Y + r.Y) / 2}
	} else if inst.kind == relative {
		anchor := solve(instructions, inst.relAnchor)
		inst.pos = coords2d.Add(anchor, inst.relVec)
	}
	return inst.pos
}

// FPVTV is between SSHT and SBQ
// BJPSVM is -200,-84 from NQQDFK
// K is at 13931,15859
func main() {
	data := strings.TrimRight(string(files.ReadFile(os.Args[1])), "\n")
	lines := strings.Split(data, "\n")
	instructions := make(map[string]Instruction)
	for _, line := range lines {
		var instruction Instruction
		if strings.Contains(line, "is at") {
			instruction.kind = absolute
			var pos coords2d.Coords2d
			var label string
			fmt.Sscanf(line, "%s is at %d,%d", &label, &pos.X, &pos.Y)
			instruction = Instruction{kind: absolute, found: true, label: label, pos: pos}
		} else if strings.Contains(line, "is between") {
			var label, l, r string
			fmt.Sscanf(line, "%s is between %s and %s", &label, &l, &r)
			instruction = Instruction{kind: between, label: label, betweenL: l, betweenR: r}
		} else if strings.Contains(line, " from ") {
			var label, anchor string
			var vec coords2d.Coords2d
			fmt.Sscanf(line, "%s is %d,%d from %s", &label, &vec.X, &vec.Y, &anchor)
			instruction = Instruction{kind: relative, label: label, relVec: vec, relAnchor: anchor}
		}
		instructions[instruction.label] = instruction
	}
	fmt.Println(solve(instructions, "SHOVEL"))
}
