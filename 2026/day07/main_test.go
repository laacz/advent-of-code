package main

import (
	"fmt"
	"testing"
)

var inputs1 = []struct {
	input  []string
	expect string
}{
	{
		input: []string{
			"A is at 10606,13707",
			"B is +17,-161 from A",
			"C is -91,+60 from D",
			"E is at 10379,13888",
			"G is +0,-0 from H",
			"SHOVEL is between F and C",
			"F is at 9960,13817",
			"D is between E and B",
		},
		expect: "10185,13797",
	},
}

// The puzzle has no example for part two, these are made up.
var inputs2 = []struct {
	input  []string
	expect string
}{
	{
		input: []string{
			"A is at 0,0",
			"M is at 3,-4",
			"M is between A and X",
		},
		expect: "6,-8",
	},
	{
		input: []string{
			"B is +2,-4 from X",
			"C is at 10,20",
			"B is between A and C",
			"B is between X and D",
			"A is at 2,2",
		},
		expect: "4,15",
	},
}

func TestPartTwo(t *testing.T) {
	for _, input := range inputs2 {
		actual := part2(input.input)

		if actual != input.expect {
			for _, line := range input.input {
				fmt.Println(line)
			}
			t.Errorf("Expected %s, got %s", input.expect, actual)
		}
	}
}

func TestPartOne(t *testing.T) {
	for _, input := range inputs1 {
		actual := part1(input.input)

		if actual != input.expect {
			for _, line := range input.input {
				fmt.Println(line)
			}
			t.Errorf("Expected %s, got %s", input.expect, actual)
		}
	}
}
