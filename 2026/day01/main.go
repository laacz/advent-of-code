package main

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

func part(list []int, isTop bool) int {
	counts := map[int]int{}
	for _, v := range list {
		counts[v]++
	}

	top := slices.SortedFunc(maps.Keys(counts), func(a, b int) int {
		if isTop {
			return cmp.Compare(counts[b], counts[a])
		}
		return cmp.Compare(counts[a], counts[b])
	})

	return top[0] * top[1] * top[2]
}
func main() {
	var list []int

	data, _ := os.ReadFile("input.txt")
	for line := range strings.FieldsSeq(string(data)) {
		var v int
		fmt.Sscanf(line, "%d", &v)
		list = append(list, v)
	}

	fmt.Println("part1", part(list, true))
	fmt.Println("part2", part(list, false))
}
