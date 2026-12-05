package main

import (
	"fmt"
	"math/big"
	"os"
	"regexp"
	"slices"
	"strings"
)

func parse(input []string) []string {
	var buttons []string

	for _, m := range regexp.MustCompile(`\[([^\]]*)\]`).FindAllStringSubmatch(strings.Join(input, " "), -1) {
		buttons = append(buttons, strings.ReplaceAll(m[1], " ", ""))
	}

	return buttons
}

func norm(s string) string {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return "0"
	}

	return n.String()
}

func press(value, button string) string {
	n, _ := new(big.Int).SetString(value, 10)

	switch {
	case button == "oct":
		return norm(n.Text(8))
	case button == "bksp":
		return norm(value[:len(value)-1])
	case button[0] == '*':
		a, _ := new(big.Int).SetString(button[1:], 10)
		return n.Mul(n, a).String()
	case button[0] == '/':
		a, _ := new(big.Int).SetString(button[1:], 10)
		return n.Quo(n, a).String()
	case strings.Contains(button, "->"):
		a, b, _ := strings.Cut(button, "->")
		return norm(strings.ReplaceAll(value, a, b))
	case value == "0":
		return norm(button)
	default:
		return norm(value + button)
	}
}

// reach sums every distinct value reachable from 0. maxPresses < 0 means no
// press limit, maxDigits < 0 means no digit limit (otherwise a press that would
// exceed it does nothing).
func reach(buttons []string, maxPresses, maxDigits int) string {
	seen := map[string]bool{"0": true}
	queue := []string{"0"}

	for presses := 0; len(queue) > 0 && presses != maxPresses; presses++ {
		var next []string
		for _, value := range queue {
			for _, button := range buttons {
				v := press(value, button)
				if maxDigits >= 0 && len(v) > maxDigits {
					continue
				}
				if !seen[v] {
					seen[v] = true
					next = append(next, v)
				}
			}
		}
		queue = next
	}

	sum := new(big.Int)
	for value := range seen {
		n, _ := new(big.Int).SetString(value, 10)
		sum.Add(sum, n)
	}

	return sum.String()
}

func part1(input []string) string {
	return reach(parse(input), 3, -1)
}

func part2(input []string) string {
	return reach(parse(input), -1, 4)
}

func main() {
	data, _ := os.ReadFile("input.txt")
	fmt.Println("part1", part1(slices.Collect(strings.FieldsSeq(string(data)))))
	fmt.Println("part2", part2(slices.Collect(strings.FieldsSeq(string(data)))))
}
