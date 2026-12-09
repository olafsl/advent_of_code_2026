package main

import "testing"

func TestParseButtonAppend(t *testing.T) {
	input := "[3]"
	number := 41
	expected := 413
	function := ParseButton(input)
	result := function(number)
	if result != expected {
		t.Errorf("Appending Failed. Input: %s, starting number: %d, expected number: %d, result: %d.", input, number, expected, result)
	}
}

func TestParseButtonMultiply(t *testing.T) {
	input := "[*3]"
	number := 41
	expected := 123
	function := ParseButton(input)
	result := function(number)
	if result != expected {
		t.Errorf("Appending Failed. Input: %s, starting number: %d, expected number: %d, result: %d.", input, number, expected, result)
	}
}

func TestParseButtonDivide(t *testing.T) {
	input := "[/3]"
	number := 41
	expected := 13
	function := ParseButton(input)
	result := function(number)
	if result != expected {
		t.Errorf("Appending Failed. Input: %s, starting number: %d, expected number: %d, result: %d.", input, number, expected, result)
	}
}

func TestParseButtonOct(t *testing.T) {
	input := "[oct]"
	number := 41
	expected := 51
	function := ParseButton(input)
	result := function(number)
	if result != expected {
		t.Errorf("Appending Failed. Input: %s, starting number: %d, expected number: %d, result: %d.", input, number, expected, result)
	}
}

func TestParseButtonBksp(t *testing.T) {
	input := "[bksp]"
	number := 41
	expected := 4
	function := ParseButton(input)
	result := function(number)
	if result != expected {
		t.Errorf("Appending Failed. Input: %s, starting number: %d, expected number: %d, result: %d.", input, number, expected, result)
	}
}

func TestParseButtonReplace(t *testing.T) {
	input := "[1->5]"
	number := 41
	expected := 45
	function := ParseButton(input)
	result := function(number)
	if result != expected {
		t.Errorf("Appending Failed. Input: %s, starting number: %d, expected number: %d, result: %d.", input, number, expected, result)
	}
}

func TestPart1(t *testing.T) {
	input := []string{"[9]", "[*9]", "[/2]", "[1->9]", "[oct]", "[bksp]"}
	result := Part1(ParseButtons(input))
	expected := 4268
	if result != expected {
		t.Errorf("Test Part 1 failed. Input: %s, expected number: %d, result: %d.", input, expected, result)
	}
}

func TestPart2(t *testing.T) {
	input := []string{"[9]", "[*9]", "[/2]", "[1->9]", "[oct]", "[bksp]"}
	result := Part2(ParseButtons(input))
	expected := 35332647
	if result != expected {
		t.Errorf("Test Part 2 failed. Input: %s, expected number: %d, result: %d.", input, expected, result)
	}
}
