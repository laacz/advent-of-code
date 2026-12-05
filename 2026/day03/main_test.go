package main

import (
	"fmt"
	"testing"
)

var inputs1 = []struct {
	input  []string
	expect int
}{
	{
		input:  []string{"#...#", ".....", ".....", ".....", "#...#"},
		expect: 1,
	},
	{
		input:  []string{".#..#", ".....", ".....", ".#..#", "....."},
		expect: 1,
	},
	{
		input:  []string{".....", ".....", ".##..", ".##..", "....."},
		expect: 1,
	},
	{
		input:  []string{"#.###", ".##.#", "##.##", ".#.#.", ".##.#"},
		expect: 1,
	},
	{
		input:  []string{"#..#", ".##.", ".##.", "#..#"},
		expect: 2,
	},
	{
		input:  []string{"#...#", ".....", "..#.#", ".....", "#.#.#"},
		expect: 2,
	},
	{
		input:  []string{"#...#..", ".......", "..#...#", ".......", "#...#..", ".......", "..#...#"},
		expect: 2,
	},
	{
		input:  []string{".##..", ".##.#", ".....", "#.##.", "..##."},
		expect: 2,
	},
	{
		input:  []string{"#.#.#", ".....", "#.#.#", ".....", "#.#.#"},
		expect: 5,
	},
	{
		input:  []string{"#####", "#####", "#####", "#####", "#####"},
		expect: 30,
	},
}

var inputs2 = []struct {
	input  []string
	expect int
}{
	{
		input:  []string{"#...#", ".....", ".....", ".....", "#...#"},
		expect: 1,
	},
	{
		input:  []string{".#...", "....#", ".....", "#....", "...#."},
		expect: 1,
	},
	{
		input:  []string{"..#..", ".....", "#...#", ".....", "..#.."},
		expect: 1,
	},
	{
		input:  []string{"....#..", ".......", "#......", ".......", "......#", ".......", "..#...."},
		expect: 1,
	},
	{
		input:  []string{"#..#..#", ".......", ".......", "#..#..#", ".......", ".......", "#..#..#"},
		expect: 6,
	},
	{
		input:  []string{"..#....", "....#..", ".#....#", "...#...", "#....#.", "..#....", "....#.."},
		expect: 6,
	},
	{
		input:  []string{"#.###", ".##.#", "##.##", ".#.#.", ".##.#"},
		expect: 5,
	},
	{
		input:  []string{"#######", "#######", "#######", "#######", "#######", "#######", "#######"},
		expect: 196,
	},
}

func TestPartOne(t *testing.T) {
	for _, input := range inputs1 {
		actual := part1(input.input)

		if actual != input.expect {
			for _, line := range input.input {
				fmt.Println(line)
			}
			t.Errorf("Expected %d, got %d", input.expect, actual)
		}
	}
}

func TestPartTwo(t *testing.T) {
	for _, input := range inputs2 {
		actual := part2(input.input)

		if actual != input.expect {
			for _, line := range input.input {
				fmt.Println(line)
			}
			t.Errorf("Expected %d, got %d", input.expect, actual)
		}
	}
}
