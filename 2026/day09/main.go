package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

var MAP = map[rune]rune{'-': '─', '|': '│', '#': '▒', '.': '·', 'L': '└', 'J': '┘', 'F': '┌', '7': '┐'}
var COST = map[byte]int{'|': 2, '-': 3, 'F': 5, '7': 7, 'L': 11, 'J': 13}
var ENDS = map[byte][2][2]int{
	'|': {{-1, 0}, {1, 0}}, '-': {{0, -1}, {0, 1}},
	'F': {{1, 0}, {0, 1}}, '7': {{1, 0}, {0, -1}},
	'L': {{-1, 0}, {0, 1}}, 'J': {{-1, 0}, {0, -1}},
}

func pprint(board []string) string {
	var sb strings.Builder
	sb.WriteString("╔" + strings.Repeat("═", len(board[0])) + "╗\n")
	for _, row := range board {
		sb.WriteString("║")
		for _, char := range row {
			sb.WriteString(string(MAP[rune(char)]))
		}
		sb.WriteString("║\n")
	}
	sb.WriteString("╚" + strings.Repeat("═", len(board[0])) + "╝")
	return sb.String()
}

func follow(board []string, y, x, dy, dx int) (int, int) {
	for {
		y, x = y+dy, x+dx
		if board[y][x] == '.' {
			return y, x
		}
		ends := ENDS[board[y][x]]
		if ends[0] == [2]int{-dy, -dx} {
			dy, dx = ends[1][0], ends[1][1]
		} else {
			dy, dx = ends[0][0], ends[0][1]
		}
	}
}
func repair(board []string, solve bool) []string {
	var input = slices.Clone(board)
	var output [][]byte = make([][]byte, len(input))
	changed := true
	for changed {
		changed = false
		for y := range len(input) {
			output[y] = make([]byte, len(input[y]))
			for x := range len(input[y]) {
				if input[y][x] != '.' {
					output[y][x] = input[y][x]
					continue
				}

				var guess byte = '.'
				var l, t, r, b int

				if x == 0 || input[y][x-1] == '|' || input[y][x-1] == 'J' || input[y][x-1] == '7' || input[y][x-1] == '#' {
					l = -1
				} else if input[y][x-1] == '.' {
					l = 0
				} else {
					l = 1
				}

				if x == len(input[y])-1 || input[y][x+1] == '|' || input[y][x+1] == 'L' || input[y][x+1] == 'F' || input[y][x+1] == '#' {
					r = -1
				} else if input[y][x+1] == '.' {
					r = 0
				} else {
					r = 1
				}

				if y == 0 || input[y-1][x] == '-' || input[y-1][x] == 'J' || input[y-1][x] == 'L' || input[y-1][x] == '#' {
					t = -1
				} else if input[y-1][x] == '.' {
					t = 0
				} else {
					t = 1
				}

				if y == len(input)-1 || input[y+1][x] == '-' || input[y+1][x] == 'F' || input[y+1][x] == '7' || input[y+1][x] == '#' {
					b = -1
				} else if input[y+1][x] == '.' {
					b = 0
				} else {
					b = 1
				}

				yes, no := 0, 0
				for _, v := range []int{l, t, r, b} {
					switch v {
					case 1:
						yes++
					case -1:
						no++
					}
				}

				if solve && yes == 1 && no < 2 {
					var ey, ex int
					switch {
					case l == 1:
						ey, ex = follow(input, y, x, 0, -1)
					case r == 1:
						ey, ex = follow(input, y, x, 0, 1)
					case t == 1:
						ey, ex = follow(input, y, x, -1, 0)
					case b == 1:
						ey, ex = follow(input, y, x, 1, 0)
					}
					switch {
					case ey == y && ex == x-1:
						l, no = -1, no+1
					case ey == y && ex == x+1:
						r, no = -1, no+1
					case ey == y-1 && ex == x:
						t, no = -1, no+1
					case ey == y+1 && ex == x:
						b, no = -1, no+1
					}
				}

				if no == 2 {
					if l == 0 {
						l = 1
					}
					if t == 0 {
						t = 1
					}
					if r == 0 {
						r = 1
					}
					if b == 0 {
						b = 1
					}
				}

				if yes == 2 || no == 2 {
					switch {
					case l == 1 && r == 1:
						guess = '-'
					case t == 1 && b == 1:
						guess = '|'
					case b == 1 && r == 1:
						guess = 'F'
					case b == 1 && l == 1:
						guess = '7'
					case t == 1 && r == 1:
						guess = 'L'
					case t == 1 && l == 1:
						guess = 'J'
					}
				}

				if guess != '.' {
					changed = true
				}

				output[y][x] = byte(guess)
			}
		}

		for y := range len(output) {
			input[y] = string(output[y])
		}
	}

	return input
}

func cost(input []string) int {
	var ret int
	for y := range len(input) {
		for x := range len(input[y]) {
			ret += COST[input[y][x]] * (1 + y + 1000*x)
		}
	}

	return ret
}

func part1(input []string) int {
	output := repair(input, false)
	fmt.Println(pprint(output))

	return cost(output)
}

func part2(input []string) int {
	output := repair(input, true)
	fmt.Println(pprint(output))

	return cost(output)
}

func main() {
	data, _ := os.ReadFile("input.txt")

	fmt.Println("part1", part1(strings.Split(strings.TrimSpace(string(data)), "\n")))
	fmt.Println("part2", part2(strings.Split(strings.TrimSpace(string(data)), "\n")))
}
