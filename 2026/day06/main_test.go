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
			"7-8",
			"6-9,8",
			"1-4,6",
			"5-7,6,2",
			"9-2,4",
			"3-1",
			"8-3",
		},
		expect: "6",
	},
}

var inputs2 = []struct {
	input   []string
	anchors []point
	light   string
	expect  string
}{
	{
		input:   inputs1[0].input,
		anchors: []point{{11, 20}, {10, 22}, {12, 20}},
		light:   "7",
		expect:  "12,22",
	},
}

func TestPartTwo(t *testing.T) {
	for _, input := range inputs2 {
		actual := locate(input.input, input.anchors, input.light)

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
