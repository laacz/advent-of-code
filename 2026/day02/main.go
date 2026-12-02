package main

import (
	"fmt"
	"os"
	"strings"
)

const PATTERN = "roygbv"

func part1(input string) int {
	pos := 0
	for _, c := range []byte(input) {
		for pos++; PATTERN[pos%len(PATTERN)] != c; pos++ {
		}
	}
	return pos
}

func part2(input string) int {
	const n = len(PATTERN)
	var sb strings.Builder
	for k := range n {
		c := PATTERN[(n-k)%n : (n-k)%n+1] // r, v, b, g, y, o
		sb.WriteString(strings.Repeat(c, strings.Count(input, c)))
	}
	return part1(sb.String())
}

func main() {
	data, _ := os.ReadFile("input.txt")
	fmt.Println("part1", part1(strings.TrimSpace(string(data))))
	fmt.Println("part2", part2(strings.TrimSpace(string(data))))
}
