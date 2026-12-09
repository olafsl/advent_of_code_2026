package main

import "testing"

func TestExamplePart1(t *testing.T) {
	input := []string{"7-8", "6-9,8", "1-4,6", "5-7,6,2", "9-2,4", "3-1", "8-3"}

	output := Part1(input)
	expected := 6

	if output != expected {
		t.Errorf("Output %d did not match expected %d", output, expected)
	}
}
