package main

import (
	"fmt"
	"testing"
)

var presses = []struct {
	value  string
	button string
	expect string
}{
	{"0", "3", "3"},
	{"3", "3", "33"},
	{"0", "*11", "0"},
	{"123", "*11", "1353"},
	{"118", "/7", "16"},
	{"16", "/7", "2"},
	{"101", "1->8", "808"},
	{"0", "0->8", "8"},
	{"123", "oct", "173"},
	{"173", "oct", "255"},
	{"26", "bksp", "2"},
	{"2", "bksp", "0"},
	{"0", "bksp", "0"},
}

var inputs1 = []struct {
	input  []string
	expect string
}{
	{
		input:  []string{"[9]", "[*9]", "[/2]", "[1->9]", "[oct]", "[bksp]"},
		expect: "4268",
	},
}

var inputs2 = []struct {
	input  []string
	expect string
}{
	{
		input:  []string{"[9]", "[*9]", "[/2]", "[1->9]", "[oct]", "[bksp]"},
		expect: "35332647",
	},
}

func TestPress(t *testing.T) {
	for _, p := range presses {
		actual := press(p.value, p.button)

		if actual != p.expect {
			t.Errorf("%s [%s]: expected %s, got %s", p.value, p.button, p.expect, actual)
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
