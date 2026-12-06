package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type point struct{ x, y int }

func parse(input []string) map[string][]string {
	wires := map[string][]string{}

	for _, line := range input {
		from, list, _ := strings.Cut(line, "-")
		for to := range strings.SplitSeq(list, ",") {
			wires[from] = append(wires[from], to)
			wires[to] = append(wires[to], from)
		}
	}

	return wires
}

func flood(wires map[string][]string, from string) map[string]int {
	dist := map[string]int{from: 0}

	for queue := []string{from}; len(queue) > 0; queue = queue[1:] {
		for _, other := range wires[queue[0]] {
			if _, ok := dist[other]; !ok {
				dist[other] = dist[queue[0]] + 1
				queue = append(queue, other)
			}
		}
	}

	return dist
}

func layout(input []string) (map[string]point, int) {
	wires := parse(input)

	var corners []string
	for light, others := range wires {
		if len(others) == 2 {
			corners = append(corners, light)
		}
	}
	slices.Sort(corners)

	da := flood(wires, corners[0])
	slices.SortStableFunc(corners, func(a, b string) int { return da[a] - da[b] })
	db := flood(wires, corners[1])
	side := da[corners[1]]

	grid := map[string]point{}
	for light := range wires {
		grid[light] = point{(da[light] - db[light] + side) / 2, (da[light] + db[light] - side) / 2}
	}

	return grid, side + 1
}

func print(grid map[string]point, size int) {
	rows := make([][]string, size)
	for y := range rows {
		rows[y] = make([]string, size)
	}
	for light, p := range grid {
		rows[p.y][p.x] = light
	}

	for _, row := range rows {
		for _, light := range row {
			fmt.Printf("%5s", light)
		}
		fmt.Println()
	}
}

func turn(p point, o int) point {
	if o&1 != 0 {
		p.x, p.y = p.y, p.x
	}
	if o&2 != 0 {
		p.x = -p.x
	}
	if o&4 != 0 {
		p.y = -p.y
	}

	return p
}

func locate(input []string, anchors []point, light string) string {
	grid, size := layout(input)
	print(grid, size)

	for o := range 8 {
		d := turn(grid["1"], o)
		d = point{anchors[0].x - d.x, anchors[0].y - d.y}

		ok := true
		for i, at := range anchors {
			p := turn(grid[strconv.Itoa(i+1)], o)
			ok = ok && point{p.x + d.x, p.y + d.y} == at
		}

		if ok {
			p := turn(grid[light], o)
			return fmt.Sprintf("%d,%d", p.x+d.x, p.y+d.y)
		}
	}

	return ""
}

func part1(input []string) string {
	grid, size := layout(input)

	for light, p := range grid {
		if p.x == size/2 && p.y == size/2 {
			return light
		}
	}

	return ""
}

func part2(input []string) string {
	return locate(input, []point{{47, 30}, {29, 59}, {56, 35}}, "2026")
}

func main() {
	data, _ := os.ReadFile("input.txt")
	fmt.Println("part1", part1(slices.Collect(strings.FieldsSeq(string(data)))))
	fmt.Println("part2", part2(slices.Collect(strings.FieldsSeq(string(data)))))
}
