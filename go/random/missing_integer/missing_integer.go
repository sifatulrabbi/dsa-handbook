// Package missinginteger
package missinginteger

import "slices"

func Solution(A []int) int {
	arr := slices.Clone(A)
	slices.Sort(arr)
	expected := 1
	for _, v := range arr {
		if v < expected {
			continue
		}
		if v > expected {
			break
		}
		expected++
	}

	return expected
}
