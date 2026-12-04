package main

import "testing"
import "advent_of_code_2026/input"

func TestPart1(t *testing.T) {

	lines, err := input.ReadLines()
	if err != nil {
		t.Fatal(err)
	}
	output := Part1(lines)
	want := 84238448
	if want != output {
		t.Errorf(`Output does not match expected test case`)
	}
}

func TestPart2(t *testing.T) {
	lines, err := input.ReadLines()
	if err != nil {
		t.Fatal(err)
	}
	output := Part2(lines)
	want := 388672872
	if want != output {
		t.Errorf(`Output does not match expected test case`)
	}
}
