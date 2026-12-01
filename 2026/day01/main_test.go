package main

import (
	"testing"
)

var inputs = []int{57, 57, 55, 57, 76, 78, 57, 45, 43, 78, 43, 76, 43, 78, 57, 45, 57, 76, 43, 43, 76}

func TestPartOne(t *testing.T) {
	expect := 186276
	actual := part(inputs, true)

	if actual != expect {
		t.Errorf("Expected %d, got %d", expect, actual)
	}
}

func TestPartTwo(t *testing.T) {
	expect := 193050
	actual := part(inputs, false)

	if actual != expect {
		t.Errorf("Expected %d, got %d", expect, actual)
	}
}
