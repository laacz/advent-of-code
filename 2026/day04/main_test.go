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
		input:  []string{"rgbrgbrgbr"},
		expect: 3,
	},
	{
		input:  []string{"?rv"},
		expect: 2,
	},
	{
		input:  []string{"o??v???y"},
		expect: 5,
	},
	{
		input:  []string{"??bg?v??"},
		expect: 4,
	},
	{
		input:  []string{"??b?????"},
		expect: 1,
	},
	{
		input:  []string{"???"},
		expect: 1,
	},
	{
		input:  []string{"rgbrgbrgbr", "?rv", "o??v???y", "??bg?v??", "??b?????", "???"},
		expect: 16,
	},
}

var inputs2 = []struct {
	input  []string
	expect int
}{
	{
		input:  []string{"rro??", "?g", "?g???", "??r?????", "??g?", "??", "yy?v?o", "???v", "b?g??", "?y??v?or", "????r?o", "??", "?????", "?r??v?r"},
		expect: 16,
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
