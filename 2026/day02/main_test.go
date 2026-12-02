package main

import (
	"testing"
)

func TestPartOne(t *testing.T) {
	var inputs = []struct {
		expect int
		input  string
	}{
		{16, "obbvb"},
		{11, "roygbv"},
		{30, "vbgyor"},
		{35, "vvvvvv"},
	}

	for _, input := range inputs {
		actual := part1(input.input)

		if actual != input.expect {
			t.Errorf("For %s, expected %d, got %d", input.input, input.expect, actual)
		}
	}
}

func TestPartTwo(t *testing.T) {
	var inputs = []struct {
		expect int
		input  string
	}{
		{32, "rybryb"},
		{33, "vrvbvg"},
		{55, "groovyyoyo"},
		{103, "roygbvroygbvroygbv"},
	}

	for _, input := range inputs {
		actual := part2(input.input)

		if actual != input.expect {
			t.Errorf("For %s, expected %d, got %d", input.input, input.expect, actual)
		}
	}
}
