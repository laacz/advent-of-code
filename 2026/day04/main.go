package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func fits(barcode string, p int) bool {
	for r := range p {
		var c byte = '?'
		for i := r; i < len(barcode); i += p {
			if barcode[i] == '?' {
				continue
			}
			if c == '?' {
				c = barcode[i]
			} else if c != barcode[i] {
				return false
			}
		}
	}

	return true
}

func part1(input []string) int {
	ret := 0

	for _, barcode := range input {
		for p := 1; p <= len(barcode); p++ {
			if fits(barcode, p) {
				ret += p
				break
			}
		}
	}

	return ret
}

func part2(input []string) int {
	return part1([]string{strings.Join(input, "")})
}

func main() {
	data, _ := os.ReadFile("input.txt")
	fmt.Println("part1", part1(slices.Collect(strings.FieldsSeq(string(data)))))
	fmt.Println("part2", part2(slices.Collect(strings.FieldsSeq(string(data)))))
}
