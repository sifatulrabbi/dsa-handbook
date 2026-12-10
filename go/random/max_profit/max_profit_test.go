package maxprofit

import (
	"slices"
	"testing"
)

func TestSolution(t *testing.T) {
	cases := []struct {
		name     string
		prices   []int
		expected int
	}{
		{"problem example", []int{23171, 21011, 21123, 21366, 21013, 21367}, 356},
		{"fluctuating prices", []int{7, 1, 5, 3, 6, 4}, 5},
		{"strictly decreasing prices", []int{7, 6, 4, 3, 1}, 0},
		{"strictly increasing prices", []int{1, 2, 3, 4, 5}, 4},
		{"best trade before the lowest price", []int{5, 2, 8, 1, 4}, 6},
		{"equal prices", []int{5, 5, 5}, 0},
		{"buy on the first day", []int{2, 8, 1}, 6},
		{"later price drop preserves earlier profit", []int{10, 1, 5, 0, 3}, 4},
		{"maximum possible profit", []int{0, 200_000}, 200_000},
		{"maximum price before minimum price", []int{200_000, 0}, 0},
		{"one day", []int{10}, 0},
		{"no days", []int{}, 0},
		{"nil prices", nil, 0},
		{"best trade after a new low", []int{8, 5, 7, 1, 6}, 5},
		{"repeat of the best buy and sell prices", []int{5, 1, 1, 8, 8, 3}, 7},
		{"only one transaction across two rises", []int{1, 4, 0, 3}, 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prices := slices.Clone(tc.prices)
			if got := Solution(prices); got != tc.expected {
				t.Errorf("Solution(%v) = %d, want %d", tc.prices, got, tc.expected)
			}
			if !slices.Equal(prices, tc.prices) {
				t.Errorf("Solution changed prices from %v to %v", tc.prices, prices)
			}
		})
	}
}

func TestSolutionMaxLength(t *testing.T) {
	const maxDays = 400_000
	lateTrade := slices.Repeat([]int{100_000}, maxDays)
	lateTrade[maxDays-2] = 0
	lateTrade[maxDays-1] = 200_000
	noTrade := make([]int, maxDays)
	for i := range noTrade[:maxDays/2] {
		noTrade[i] = 200_000
	}

	cases := []struct {
		name     string
		prices   []int
		expected int
	}{
		{"buy and sell on the last two days", lateTrade, 200_000},
		{"no profitable trade", noTrade, 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prices := slices.Clone(tc.prices)
			if got := Solution(prices); got != tc.expected {
				t.Errorf("Solution returned %d for %d days, want %d", got, len(prices), tc.expected)
			}
			if !slices.Equal(prices, tc.prices) {
				t.Errorf("Solution changed the input prices")
			}
		})
	}
}
