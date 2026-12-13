package main

import "testing"

func TestIsEmptyString(t *testing.T) {
	if !IsEmptyString("") {
		t.Errorf("Expected true for empty string")
	}
	if IsEmptyString("not empty") {
		t.Errorf("Expected false for non-empty string")
	}
}
