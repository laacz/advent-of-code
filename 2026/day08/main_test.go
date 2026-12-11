package main

import (
	"testing"
)

func TestPartOne(t *testing.T) {
	expect := "dceacbed"
	actual := part1("abcde", 60, 8)

	if actual != expect {
		t.Errorf("Expected %s, got %s", expect, actual)
	}
}

func TestPartTwo(t *testing.T) {
	expect := "edebcaac"
	actual := part1("abcde", 100000000000060, 8)

	if actual != expect {
		t.Errorf("Expected %s, got %s", expect, actual)
	}
}
