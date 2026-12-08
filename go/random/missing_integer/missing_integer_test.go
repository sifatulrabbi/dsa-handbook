package missinginteger

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func TestSolution(t *testing.T) {
	cases := []struct {
		name     string
		input    []int
		expected int
	}{
		{"problem example", []int{1, 3, 6, 4, 1, 2}, 5},
		{"consecutive from one", []int{1, 2, 3}, 4},
		{"all negative", []int{-1, -3}, 1},
		{"one is missing", []int{2, 3, 4}, 1},
		{"only duplicates of one", []int{1, 1, 1}, 2},
		{"negatives zero and positives", []int{-3, -1, 0, 1, 2}, 3},
		{"only zero", []int{0}, 1},
		{"single one", []int{1}, 2},
		{"single large positive", []int{1_000_000}, 1},
		{"single min value", []int{-1_000_000}, 1},
		{"unsorted with gap", []int{5, 3, 1, 2}, 4},
		{"descending consecutive", []int{4, 3, 2, 1}, 5},
		{"duplicates around the gap", []int{1, 1, 2, 2, 4, 4}, 3},
		{"duplicates without gap", []int{3, 1, 2, 3, 2, 1}, 4},
		{"gap after negatives and zeros", []int{-5, 0, 0, 1, 3}, 2},
		{"extremes only", []int{-1_000_000, 1_000_000}, 1},
		{"one and max", []int{1, 1_000_000}, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Solution(slices.Clone(tc.input)); got != tc.expected {
				t.Errorf("input: %v, expected: %d, got: %d", tc.input, tc.expected, got)
			}
		})
	}
}

func TestSolutionDoesNotMutateInput(t *testing.T) {
	input := []int{3, -1, 2, 1}
	original := slices.Clone(input)

	Solution(input)

	if !slices.Equal(input, original) {
		t.Errorf("input mutated: before %v, after %v", original, input)
	}
}

func TestSolutionMaxSizeInputs(t *testing.T) {
	const n = 100_000

	full := make([]int, n)
	for i := range full {
		full[i] = n - i
	}
	if got := Solution(full); got != n+1 {
		t.Errorf("1..%d shuffled descending: expected %d, got %d", n, n+1, got)
	}

	withHoleAtEnd := slices.Clone(full)
	withHoleAtEnd[0] = -1
	if got := Solution(withHoleAtEnd); got != n {
		t.Errorf("1..%d missing %d: expected %d, got %d", n, n, n, got)
	}

	allMax := make([]int, n)
	for i := range allMax {
		allMax[i] = 1_000_000
	}
	if got := Solution(allMax); got != 1 {
		t.Errorf("all elements 1,000,000: expected 1, got %d", got)
	}
}

func TestSolutionMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 1_000 {
		n := 1 + rng.IntN(20)
		input := make([]int, n)
		for i := range input {
			input[i] = rng.IntN(25) - 5
		}

		if got, want := Solution(slices.Clone(input)), bruteForce(input); got != want {
			t.Fatalf("input: %v, expected: %d, got: %d", input, want, got)
		}
	}
}

func bruteForce(a []int) int {
	for candidate := 1; ; candidate++ {
		if !slices.Contains(a, candidate) {
			return candidate
		}
	}
}
