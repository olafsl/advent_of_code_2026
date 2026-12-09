package main

import "testing"

func TestPart1(t *testing.T) {
	input := []string{"Seed: abcde", "Password start: 60", "Password length: 8"}
	expected := "dceacbed"
	result := PartA(input)
	if result != expected {
		t.Errorf("Test Part 1 failed. Input: %s, expected: %s, got: %s", input, expected, result)
	}
}

func TestPart2(t *testing.T) {
	input := []string{"Seed: abcde", "Password start: 60", "Password length: 8"}
	expected := "edebcaac"
	result := PartB(input)
	if result != expected {
		t.Errorf("Test Part 2 failed. Input: %s, expected: %s, got: %s", input, expected, result)
	}
}
