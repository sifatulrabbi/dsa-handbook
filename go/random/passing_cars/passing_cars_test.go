package passingcars

import (
	"slices"
	"testing"
)

func TestSolution(t *testing.T) {
	cases := []struct {
		name     string
		input    []int
		expected int
	}{
		{"problem example", []int{0, 1, 0, 1, 1}, 5},
		{"east then west", []int{0, 1}, 1},
		{"west then east", []int{1, 0}, 0},
		{"two east then two west", []int{0, 0, 1, 1}, 4},
		{"all west", []int{1, 1, 1}, 0},
		{"all east", []int{0, 0, 0}, 0},
		{"alternating from east", []int{0, 1, 0, 1}, 3},
		{"single east", []int{0}, 0},
		{"single west", []int{1}, 0},
		{"extra east before alternating directions", []int{0, 0, 1, 0, 1}, 5},
		{"alternating from west", []int{1, 0, 1, 0}, 1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			input := slices.Clone(tc.input)
			if got := Solution(input); got != tc.expected {
				t.Errorf("Solution(%v) = %d, want %d", tc.input, got, tc.expected)
			}
			if !slices.Equal(input, tc.input) {
				t.Errorf("Solution changed input order from %v to %v", tc.input, input)
			}
		})
	}
}

func TestSolutionPairLimit(t *testing.T) {
	atLimit := append(make([]int, 20_000), slices.Repeat([]int{1}, 50_000)...)
	oneOverLimit := append([]int{0, 1}, atLimit[1:]...)
	maxSize := append(make([]int, 50_000), slices.Repeat([]int{1}, 50_000)...)

	cases := []struct {
		name     string
		input    []int
		expected int
	}{
		{"exactly one billion pairs", atLimit, 1_000_000_000},
		{"one pair over the limit", oneOverLimit, -1},
		{"maximum size with 2.5 billion pairs", maxSize, -1},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Solution(tc.input); got != tc.expected {
				t.Errorf("Solution returned %d for %d cars, want %d", got, len(tc.input), tc.expected)
			}
		})
	}
}
