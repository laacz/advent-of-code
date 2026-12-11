package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Op struct {
	Op    byte
	N     int
	Cond  byte
	Limit int
}

func (o Op) Apply(acc int) int {
	switch o.Cond {
	case '<':
		if acc >= o.Limit {
			return acc
		}
	case '>':
		if acc <= o.Limit {
			return acc
		}
	}

	switch o.Op {
	case '+':
		acc += o.N
	case '-':
		acc = o.N - acc
	}
	return acc
}

type Band struct {
	Lo, Hi int
}

func (o Op) Undo(b Band) []Band {
	ran := Band{b.Lo - o.N, b.Hi - o.N}
	if o.Op == '-' {
		ran = Band{o.N - b.Hi, o.N - b.Lo}
	}
	skipped := b

	switch o.Cond {
	case '<':
		ran.Hi = min(ran.Hi, o.Limit-1)
		skipped.Lo = max(skipped.Lo, o.Limit)
	case '>':
		ran.Lo = max(ran.Lo, o.Limit+1)
		skipped.Hi = min(skipped.Hi, o.Limit)
	default:
		return []Band{ran}
	}

	var ret []Band
	for _, c := range []Band{ran, skipped} {
		if c.Lo <= c.Hi {
			ret = append(ret, c)
		}
	}
	return ret
}

func merge(bands []Band) []Band {
	slices.SortFunc(bands, func(a, b Band) int { return cmp.Compare(a.Lo, b.Lo) })

	var ret []Band
	for _, b := range bands {
		if last := len(ret) - 1; last >= 0 && b.Lo <= ret[last].Hi+1 {
			ret[last].Hi = max(ret[last].Hi, b.Hi)
			continue
		}
		ret = append(ret, b)
	}
	return ret
}

type Program []Op

func (p Program) Run(input int) int {
	acc := input
	for _, op := range p {
		acc = op.Apply(acc)
	}

	return acc
}

func (p Program) Unrun(output int) []Band {
	bands := []Band{{output, output}}
	for i := len(p) - 1; i >= 0; i-- {
		var prev []Band
		for _, b := range bands {
			prev = append(prev, p[i].Undo(b)...)
		}
		bands = merge(prev)
	}

	return bands
}

func parse(input []byte) []Op {
	atoi := func(s string) int {
		n, err := strconv.Atoi(s)
		if err != nil {
			panic(err)
		}
		return n
	}

	var ops []Op
	for _, line := range strings.Split(string(input), "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if len(f) != 5 && len(f) != 9 {
			panic("bad line: " + line)
		}
		op := Op{Op: f[3][0]}
		switch op.Op {
		case '+':
			op.N = atoi(f[4])
		case '-':
			op.N = atoi(f[2])
		default:
			panic("bad operator: " + line)
		}
		if len(f) == 9 {
			op.Cond, op.Limit = f[7][0], atoi(f[8])
		}
		ops = append(ops, op)
	}
	return ops
}

func part1(input Program) int {
	return input.Run(2026)
}

func part2(input Program) int {
	ret := 0
	for _, b := range input.Unrun(2026) {
		ret += b.Hi - b.Lo + 1
	}
	return ret
}

func main() {
	data, _ := os.ReadFile("input.txt")

	fmt.Println("part1", part1(parse(data)))
	fmt.Println("part2", part2(parse(data)))
}
