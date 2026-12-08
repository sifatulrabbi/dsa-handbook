// Package missinginteger
package missinginteger

// initial
// func Solution(A []int) int {
// 	arr := slices.Clone(A)
// 	slices.Sort(arr)
// 	expected := 1
// 	for _, v := range arr {
// 		if v < expected {
// 			continue
// 		}
// 		if v > expected {
// 			break
// 		}
// 		expected++
// 	}
//
// 	return expected
// }

func Solution(A []int) int {
	seen := make([]bool, len(A)+2)
	for _, v := range A {
		if v >= 1 && v <= len(A)+1 {
			seen[v] = true
		}
	}

	for i := 1; ; i++ {
		if !seen[i] {
			return i
		}
	}
}
