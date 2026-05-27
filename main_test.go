package main

import "testing"

func TestAddition(t *testing.T) {
	result := 2 + 2

	if result != 4 {
		t.Errorf("Test Failed")
	}
}