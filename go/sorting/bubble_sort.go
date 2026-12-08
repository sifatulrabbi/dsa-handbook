// Package sorting
package sorting

func BubbleSort(a []int) []int {
	l := len(a)
	if l < 2 {
		return a
	}

	for i := 0; i < l-1; i++ {
		for j := i + 1; j < l; j++ {
			if a[i] > a[j] {
				a[j], a[i] = a[i], a[j]
			}
		}
	}

	return a
}
