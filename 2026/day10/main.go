package main

import (
	"fmt"
	"os"
	"strings"
)

type point struct{ y, x int }

var DIRS = []point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
var PIPES = map[int]rune{3: '│', 12: '─', 10: '┌', 6: '┐', 9: '└', 5: '┘'}
var COLORS = []int{138, 144, 108, 109, 103, 139, 137, 107, 110, 174, 143, 146}

func flood(board []string) map[point]int {
	color := map[point]int{}
	var count int

	for y := range len(board) {
		for x := range len(board[y]) {
			if _, ok := color[point{y, x}]; ok || board[y][x] == '#' {
				continue
			}

			color[point{y, x}] = count
			for queue := []point{{y, x}}; len(queue) > 0; queue = queue[1:] {
				for _, d := range DIRS {
					next := point{queue[0].y + d.y, queue[0].x + d.x}
					if _, ok := color[next]; !ok && board[next.y][next.x] != '#' {
						color[next] = count
						queue = append(queue, next)
					}
				}
			}
			count++
		}
	}

	return color
}

func trace(board []string) map[point]rune {
	pipes := map[point]rune{}

	for y := range len(board) {
		for x := range len(board[y]) {
			if board[y][x] != '@' {
				continue
			}

			path := walk(board, point{y, x})
			for i := 1; i < len(path)-1; i++ {
				var ends int
				for j, d := range DIRS {
					near := point{path[i].y + d.y, path[i].x + d.x}
					if near == path[i-1] || near == path[i+1] {
						ends |= 1 << j
					}
				}
				pipes[path[i]] = PIPES[ends]
			}
		}
	}

	return pipes
}

func pprint(board []string) string {
	var sb strings.Builder
	color, pipes := flood(board), trace(board)

	for y, row := range board {
		fmt.Fprintf(&sb, " ")
		for x, char := range row {
			if char == '.' {
				char = '·'
			}
			if pipe, ok := pipes[point{y, x}]; ok {
				char = pipe
			}
			if c, ok := color[point{y, x}]; ok {
				fmt.Fprintf(&sb, "\x1b[30;48;5;%dm%c\x1b[0m", COLORS[c%len(COLORS)], char)
			} else {
				sb.WriteString(string(char))
			}
		}
		sb.WriteString("\n")
	}

	return sb.String()
}

func walk(input []string, from point) []point {
	prev := map[point]point{from: from}

	for queue := []point{from}; len(queue) > 0; queue = queue[1:] {
		p := queue[0]
		if input[p.y][p.x] == 'S' {
			path := []point{p}
			for p != from {
				p = prev[p]
				path = append(path, p)
			}
			return path
		}

		for _, d := range DIRS {
			next := point{p.y + d.y, p.x + d.x}
			if _, ok := prev[next]; !ok && input[next.y][next.x] != '#' {
				prev[next] = p
				queue = append(queue, next)
			}
		}
	}

	return nil
}

func part1(input []string) int {
	ret, steps := 1, 0
	fmt.Println(pprint(input))

	for y := range len(input) {
		if input[y] == "" {
			ret, steps = ret*steps, 0
		}
		for x := range len(input[y]) {
			if input[y][x] == '@' {
				steps += len(walk(input, point{y, x})) - 1
			}
		}
	}

	return ret * steps
}

func distances(board []string, robots []point) map[point]int {
	dist := map[point]int{}

	for _, robot := range robots {
		from := walk(board, robot)[0]
		dist[from] = 0

		for queue := []point{from}; len(queue) > 0; queue = queue[1:] {
			for _, d := range DIRS {
				next := point{queue[0].y + d.y, queue[0].x + d.x}
				if _, ok := dist[next]; !ok && board[next.y][next.x] != '#' {
					dist[next] = dist[queue[0]] + 1
					queue = append(queue, next)
				}
			}
		}
	}

	return dist
}

func broadcast(board []string, robots []point) int {
	dist := distances(board, robots)
	guess := func(robots []point) int {
		var ret int
		for _, r := range robots {
			ret = max(ret, dist[r])
		}
		return ret
	}

	steps := map[string]int{fmt.Sprint(robots): 0}
	queue := map[int][][]point{guess(robots): {robots}}

	for total := guess(robots); ; total++ {
		for len(queue[total]) > 0 {
			robots, queue[total] = queue[total][0], queue[total][1:]
			n, left := steps[fmt.Sprint(robots)], guess(robots)
			if n+left != total {
				continue
			}
			if left == 0 {
				return n
			}

			for _, d := range DIRS {
				next := make([]point, len(robots))
				for i, r := range robots {
					next[i] = r
					if board[r.y+d.y][r.x+d.x] != '#' {
						next[i] = point{r.y + d.y, r.x + d.x}
					}
				}

				if at, ok := steps[fmt.Sprint(next)]; !ok || at > n+1 {
					steps[fmt.Sprint(next)] = n + 1
					queue[n+1+guess(next)] = append(queue[n+1+guess(next)], next)
				}
			}
		}
	}
}

func part2(input []string) int {
	ret := 1
	var robots []point

	for y := range len(input) {
		if input[y] == "" {
			ret, robots = ret*broadcast(input, robots), nil
		}
		for x := range len(input[y]) {
			if input[y][x] == '@' {
				robots = append(robots, point{y, x})
			}
		}
	}

	return ret * broadcast(input, robots)
}

func main() {
	data, _ := os.ReadFile("input.txt")

	fmt.Println("part1", part1(strings.Split(strings.TrimSpace(string(data)), "\n")))
	fmt.Println("part2", part2(strings.Split(strings.TrimSpace(string(data)), "\n")))
}
