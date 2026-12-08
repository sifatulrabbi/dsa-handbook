package tapeequilibrium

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
		{"problem example", []int{3, 1, 2, 4, 3}, 1},
		{"two elements", []int{1, 2}, 1},
		{"equal pair", []int{5, 5}, 0},
		{"all negative", []int{-3, -1, -2}, 0},
		{"ascending", []int{1, 2, 3, 4, 5}, 3},
		{"descending", []int{5, 4, 3, 2, 1}, 3},
		{"extremes pair", []int{-1_000, 1_000}, 2_000},
		{"all zeros", []int{0, 0, 0}, 0},
		{"mixed signs balanced at last split", []int{5, -10, 5, 0}, 0},
		{"best split is first and left is heavier", []int{10, 1, 1}, 8},
		{"best split is last and right is heavier", []int{1, 1, 10}, 8},
		{"negative heavy left", []int{-10, 1, 1}, 10},
		{"zero total without a balanced split", []int{2, -1, -1}, 2},
		{"dominant middle element", []int{1, 1_000, 1}, 1_000},
		{"alternating extremes", []int{1_000, -1_000, 1_000, -1_000}, 0},
		{"three max values", []int{1_000, 1_000, 1_000}, 1_000},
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

	allMax := make([]int, n)
	for i := range allMax {
		allMax[i] = 1_000
	}
	if got := Solution(allMax); got != 0 {
		t.Errorf("%d elements all 1,000: expected 0, got %d", n, got)
	}

	allMin := make([]int, n)
	for i := range allMin {
		allMin[i] = -1_000
	}
	if got := Solution(allMin); got != 0 {
		t.Errorf("%d elements all -1,000: expected 0, got %d", n, got)
	}

	oddTotal := make([]int, n)
	for i := range oddTotal {
		oddTotal[i] = 1
	}
	oddTotal[0] = 1_000
	if got := Solution(oddTotal); got != 1 {
		t.Errorf("1,000 followed by %d ones: expected 1, got %d", n-1, got)
	}
}

func TestSolutionMatchesBruteForce(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for range 1_000 {
		n := 2 + rng.IntN(19)
		input := make([]int, n)
		for i := range input {
			input[i] = rng.IntN(2_001) - 1_000
		}

		if got, want := Solution(slices.Clone(input)), bruteForce(input); got != want {
			t.Fatalf("input: %v, expected: %d, got: %d", input, want, got)
		}
	}
}

func bruteForce(a []int) int {
	best := -1
	for split := 1; split < len(a); split++ {
		left, right := 0, 0
		for _, v := range a[:split] {
			left += v
		}
		for _, v := range a[split:] {
			right += v
		}
		diff := left - right
		if diff < 0 {
			diff = -diff
		}
		if best == -1 || diff < best {
			best = diff
		}
	}
	return best
}
