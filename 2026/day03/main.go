package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func part1(input []string) int {
	ret := 0

	for y := range len(input) {
		for x := range len(input[0]) {
			if input[y][x] == '#' {
				for i := y + 1; i < len(input) && x+i-y < len(input[0]); i++ {
					if input[i][x+i-y] == '#' && input[i][x] == '#' && input[y][x+i-y] == '#' {
						ret += 1
					}
				}
			}
		}
	}

	return ret
}

func part2(input []string) int {
	ret := 0

	for y := range len(input) {
		for x := range len(input[0]) {
			if input[y][x] == '#' {
				for dx := 1; x+dx < len(input[0]); dx++ {
					for dy := 0; dy <= x && y+dx+dy < len(input); dy++ {
						if input[y+dy][x+dx] == '#' && input[y+dy+dx][x+dx-dy] == '#' && input[y+dx][x-dy] == '#' {
							ret += 1
						}
					}
				}
			}
		}
	}

	return ret
}

func main() {
	data, _ := os.ReadFile("input.txt")
	fmt.Println("part1", part1(slices.Collect(strings.FieldsSeq(string(data)))))
	fmt.Println("part2", part2(slices.Collect(strings.FieldsSeq(string(data)))))
}
