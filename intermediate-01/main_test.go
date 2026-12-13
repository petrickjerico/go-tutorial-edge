package main

import (
	"bytes"
	"io"
	"os"
	"testing"
)

func TestCalculate(t *testing.T) {
	result := Calculate(3)
	if result != 5 {
		t.Errorf("Expected 5, got %d", result)
	}
}

func TestTableCalculate(t *testing.T) {
	var tests = []struct {
		input    int
		expected int
	}{
		{2, 4},
		{-1, 1},
		{0, 2},
		{-5, -3},
		{99999, 100001},
	}

	for _, test := range tests {
		if output := Calculate(test.input); output != test.expected {
			t.Errorf("Test Failed: %d inputted, %d expected, received: %d", test.input, test.expected, output)
		}
	}
}

func TestCalculateSubtests(t *testing.T) {
	tests := []struct {
		name     string
		input    int
		expected int
	}{
		{"positive", 2, 4},
		{"negative", -1, 1},
		{"zero", 0, 2},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if output := Calculate(test.input); output != test.expected {
				t.Errorf("expected %d, got %d", test.expected, output)
			}
		})
	}
}

func TestCalculateParallel(t *testing.T) {
	t.Parallel()
	if Calculate(2) != 4 {
		t.Error("Expected 2 + 2 to equal 4")
	}
}

func FuzzCalculate(f *testing.F) {
	f.Add(1)
	f.Add(0)
	f.Add(-5)

	f.Fuzz(func(t *testing.T, input int) {
		result := Calculate(input)
		if result != input+2 {
			t.Errorf("Calculate(%d) = %d, want %d", input, result, input+2)
		}
	})
}

func TestMainOutput(t *testing.T) {
	// Save the original stdout and restore it when done
	oldStdout := os.Stdout
	defer func() { os.Stdout = oldStdout }()

	r, w, _ := os.Pipe()
	os.Stdout = w

	main()

	// Close the writer so io.Copy knows when to stop reading
	w.Close()

	var buf bytes.Buffer
	io.Copy(&buf, r)

	got := buf.String()
	want := "Hello, World!\n"

	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
