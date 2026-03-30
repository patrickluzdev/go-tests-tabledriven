package parser_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/patrickluzdev/go-tests-tabledriven/parser"
)

func TestSumFromJSON(t *testing.T) {
	want := 15
	file, err := os.ReadFile(filepath.Join("testdata", "numbers.json"))
	if err != nil {
		t.Fatal(err)
	}

	got, err := parser.SumFromJSON(file)

	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestSumFromJSON_EmptyArray_ReturnsZero(t *testing.T) {
	jsonData := []byte(`{"numbers": []}`)
	want := 0

	got, err := parser.SumFromJSON(jsonData)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestSumFromJSON_InvalidJSON_ReturnsError(t *testing.T) {
	jsonData := []byte(`{"numbers": [}`)

	_, err := parser.SumFromJSON(jsonData)

	if err == nil {
		t.Fatal("expected error but got nil")
	}
}
