package main

import (
	"testing"
)

func TestPartOne(t *testing.T) {
	var inputs = []struct {
		board     []string
		printTime int
	}{
		{[]string{"...#..", "......", "F...F.", "L..7..", "......", "...#.."}, 290521},
		{[]string{"...", ".#.", "..."}, 50104},
		{[]string{"..........", ".|.F..|...", "..|....-..", "...L.F-..J", "L...#...-.", ".....-...|", "..7#L..|..", "|.........", "..||..-.-.", ".........."}, 1853455},
	}

	for _, input := range inputs {
		actual := part1(input.board)
		if actual != input.printTime {
			t.Errorf("Expected %d, got %d", input.printTime, actual)
		}
	}
}

func TestPartTwo(t *testing.T) {
	var inputs = []struct {
		board     []string
		printTime int
	}{
		{[]string{"...#..", "......", "F...F.", "L..7..", "......", "...#.."}, 662985},
		{[]string{"..........", ".|.F..|...", "..|....-..", "...L.F-..J", "L...#...-.", ".....-...|", "..7#L..|..", "|.........", "..||..-.-.", ".........."}, 2663193},
	}

	for _, input := range inputs {
		actual := part2(input.board)
		if actual != input.printTime {
			t.Errorf("Expected %d, got %d", input.printTime, actual)
		}
	}
}
