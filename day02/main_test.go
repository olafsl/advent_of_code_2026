package main

import "testing"

func TestPart1(t *testing.T) {
	// if Part1("roygbv") != 11 {
	// 	t.Errorf(`Output for "roygbv" does not match 11, but got %d`, Part1("roygbv"))
	// }
	// if Part1("vbgyor") != 30 {
	// 	t.Errorf(`Output for "vbgyor" does not match 30, but got %d`, Part1("vbgyor"))
	// }
	// if Part1("vvvvvv") != 35 {
	// 	t.Errorf(`Output for "vvvvvv" does not match 35, but got %d`, Part1("vvvvvv"))
	// }
}

func TestPart2(t *testing.T) {
	if Part2("rybryb") != 32 {
		t.Errorf(`Output for "rybryb" does not match 32, but got %d`, Part2("rybryb"))
	}	
	if Part2("vrvbvg") != 33 {
		t.Errorf(`Output for "vrvbvg" does not match 33, but got %d`, Part1("vrvbvg"))
	}
	if Part2("groovyyoyo") != 55 {
		t.Errorf(`Output for "groovyyoyo" does not match 55, but got %d`, Part1("groovyyoyo"))
	}
	if Part2("roygbvroygbvroygbv") != 103 {
		t.Errorf(`Output for "roygbvroygbvroygbv" does not match 103, but got %d`, Part1("roygbvroygbvroygbv"))
	}
}