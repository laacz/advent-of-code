package main

import (
	"testing"
)

const input = `acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`

func TestPartOne(t *testing.T) {
	actual := part1(parse([]byte(input)))

	if actual != 3545 {
		t.Errorf("Expected %d, got %d", 3545, actual)
	}
}

func TestPartTwo(t *testing.T) {
	actual := part2(parse([]byte(input)))

	if actual != 40 {
		t.Errorf("Expected %d, got %d", 40, actual)
	}
}
