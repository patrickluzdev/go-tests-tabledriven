package calc_test

import (
	"testing"

	"github.com/patrickluzdev/go-tests-tabledriven/calc"
)

func TestAdd(t *testing.T) {

	tests := []struct {
		name string
		a    int
		b    int
		want int
	}{
		{name: "zero values", a: 0, b: 0, want: 0},
		{name: "negative plus positive", a: -1, b: 1, want: 0},
		{name: "both negative", a: -2, b: -3, want: -5},
		{name: "positive values", a: 2, b: 3, want: 5},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := calc.Add(tt.a, tt.b)
			assetEqual(t, got, tt.want)
		})
	}
}

func TestSubtract(t *testing.T) {
	tests := []struct {
		name string
		a    int
		b    int
		want int
	}{
		{name: "negative plus positive", a: -1, b: 1, want: -2},
		{name: "both negative", a: -2, b: -3, want: 1},
		{name: "positive values", a: 2, b: 3, want: -1},
	}
	t.Log("setting up TestSubtract")
	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := calc.Subtract(tt.a, tt.b)
			assetEqual(t, got, tt.want)
		})
	}

	t.Cleanup(func() {
		t.Log("cleaning up TestSubtract")
	})
}

func assetEqual(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}
