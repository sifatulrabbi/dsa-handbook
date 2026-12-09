// Package passingcars
package passingcars

func Solution(A []int) int {
	passing := 0
	zeroes := 0
	for _, v := range A {
		if v == 0 {
			zeroes++
			continue
		}
		passing += zeroes
	}
	if passing > 1000000000 {
		return -1
	}
	return passing
}
