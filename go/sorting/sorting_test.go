// Package sorting
package sorting

import (
	"slices"
	"testing"
)

func TestBubbleSort(t *testing.T) {
	for _, a := range TestCases {
		expected := slices.Clone(a)
		slices.Sort(expected)

		result := BubbleSort(slices.Clone(a))

		if !slices.Equal(result, expected) {
			t.Errorf(
				"input: %v, expected: %v, got: %v",
				a, expected, result,
			)
		}
	}
}
