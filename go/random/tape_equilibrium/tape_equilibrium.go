// Package tapeequilibrium
package tapeequilibrium

import "math"

func Solution(A []int) int {
	total := 0
	for _, v := range A {
		total += v
	}

	left := 0
	best := math.MaxInt

	for i := 0; i < len(A)-1; i++ {
		left += A[i]
		right := total - left
		diff := left - right
		if diff < 0 {
			diff = -diff
		}
		if diff < best {
			best = diff
		}
	}

	return best
}
