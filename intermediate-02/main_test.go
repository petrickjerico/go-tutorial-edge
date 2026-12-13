package main_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	. "intermediate-02"
)

type AddResult struct {
	x        int
	y        int
	expected int
}

var addResults = []AddResult{
	{2, 3, 5},
	{0, 0, 0},
	{-1, -1, -2},
}

func TestAdd(t *testing.T) {
	for _, ar := range addResults {
		result := Add(ar.x, ar.y)
		if result != ar.expected {
			t.Errorf("Add(%d, %d) = %d; want %d", ar.x, ar.y, result, ar.expected)
		}
	}
}

func TestReadFile(t *testing.T) {
	data, err := os.ReadFile("testdata/test.data")
	if err != nil {
		t.Errorf("Failed to read file: %v", err)
	}
	if string(data) != "test data" {
		t.Errorf("Unexpected file content: %s", string(data))
	}
}

func TestHttpRequest(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "Hello, World!")
	})

	// this is where the Go httptest package is used to create
	// a mock test HTTP request
	request := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, request)

	response := w.Result()
	if response.StatusCode != http.StatusOK {
		t.Errorf("Unexpected status code: %d", response.StatusCode)
	}

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Errorf("Failed to read response body: %v", err)
	}
	if string(body) != "Hello, World!" {
		t.Errorf("Unexpected response body: %s", string(body))
	}
}
