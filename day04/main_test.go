package main

import "testing"

func TestInstructionsRequired(t *testing.T) {
	barcodes := map[string]int{
		"rgbrgbrgbr": 3,
		"?rv":        2,
		"o??v???y":   5,
		"??bg?v??":   4,
		"??b?????":   1,
		"???":        1,
	}

	for barcode, expected := range barcodes {
		result := InstructionsRequired(barcode)
		if result != expected {
			t.Errorf("Barcode: %s\nExpected %d, got %d", barcode, expected, result)
		}
	}
}
