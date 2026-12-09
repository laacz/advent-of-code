package main

import (
	"fmt"
	"math/big"
	"os"
	"strings"
)

type equation struct {
	coef map[string]*big.Rat
	sum  [2]*big.Rat
}

func (eq *equation) add(other equation, k *big.Rat) {
	for name, c := range other.coef {
		if eq.coef[name] == nil {
			eq.coef[name] = new(big.Rat)
		}
		eq.coef[name].Add(eq.coef[name], new(big.Rat).Mul(c, k))
		if eq.coef[name].Sign() == 0 {
			delete(eq.coef, name)
		}
	}
	for i := range eq.sum {
		eq.sum[i].Add(eq.sum[i], new(big.Rat).Mul(other.sum[i], k))
	}
}

func parse(input []string) []equation {
	var eqs []equation

	for _, line := range input {
		f := strings.Fields(line)
		if len(f) < 4 {
			continue
		}

		eq := equation{map[string]*big.Rat{}, [2]*big.Rat{new(big.Rat), new(big.Rat)}}

		term := func(name string, c int64) {
			one := equation{map[string]*big.Rat{name: big.NewRat(c, 1)}, [2]*big.Rat{new(big.Rat), new(big.Rat)}}
			eq.add(one, big.NewRat(1, 1))
		}
		at := func(s string) {
			var x, y int64
			fmt.Sscanf(s, "%d,%d", &x, &y)
			eq.sum = [2]*big.Rat{big.NewRat(x, 1), big.NewRat(y, 1)}
		}

		switch f[2] {
		case "at":
			at(f[3])
			term(f[0], 1)
		case "between":
			term(f[0], 2)
			term(f[3], -1)
			term(f[5], -1)
		default:
			at(f[2])
			term(f[0], 1)
			term(f[4], -1)
		}
		eqs = append(eqs, eq)
	}

	return eqs
}

func locate(eqs []equation, name string) string {
	pivot := map[string]int{}

	for i, eq := range eqs {
		var v string
		for v = range eq.coef {
			break
		}
		if v == "" {
			if eq.sum[0].Sign() != 0 || eq.sum[1].Sign() != 0 {
				panic("instructions disagree")
			}
			continue
		}

		k := new(big.Rat).Inv(eq.coef[v])
		for _, c := range eq.coef {
			c.Mul(c, k)
		}
		for _, s := range eq.sum {
			s.Mul(s, k)
		}
		for j := range eqs {
			if c, ok := eqs[j].coef[v]; ok && j != i {
				eqs[j].add(eq, new(big.Rat).Neg(c))
			}
		}
		pivot[v] = i
	}

	i, ok := pivot[name]
	if !ok || len(eqs[i].coef) != 1 {
		return ""
	}
	if x, y := eqs[i].sum[0], eqs[i].sum[1]; x.IsInt() && y.IsInt() {
		return x.Num().String() + "," + y.Num().String()
	}

	panic(name + " coords bad are")
}

func part1(input []string) string {
	return locate(parse(input), "SHOVEL")
}

func part2(input []string) string {
	return locate(parse(input), "X")
}

func main() {
	data, _ := os.ReadFile("input.txt")
	fmt.Println("part1", part1(strings.Split(strings.TrimSpace(string(data)), "\n")))
	fmt.Println("part2", part2(strings.Split(strings.TrimSpace(string(data)), "\n")))
}
