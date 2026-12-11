package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func value(line string) string {
	_, v, _ := strings.Cut(line, ":")
	return strings.TrimSpace(v)
}

func parse(input []string) (seed string, start int, length int) {
	seed = value(input[0])
	start, _ = strconv.Atoi(value(input[1]))
	length, _ = strconv.Atoi(value(input[2]))
	return seed, start, length
}

func charAt(seed string, p int) byte {
	for p >= len(seed) {
		q := p - len(seed)

		n := int((1 + math.Sqrt(float64(1+8*q))) / 2)
		for n*(n-1)/2 > q {
			n--
		}
		for n*(n+1)/2 <= q {
			n++
		}

		k := q - n*(n-1)/2
		p = 2*n - 2 - k
	}
	return seed[p]
}

func part1(seed string, start int, length int) string {
	out := make([]byte, length)
	for i := range out {
		out[i] = charAt(seed, start-1+i)
	}
	return string(out)
}
func main() {
	data, _ := os.ReadFile("input.txt")
	var seed, start, length = parse(strings.Split(strings.TrimSpace(string(data)), "\n"))

	fmt.Println("seed", seed, "start", start, "length", length)
	fmt.Println("part1", part1(seed, start, length))
	fmt.Println("part2", part1(seed, start+100000000000000, length))
}
