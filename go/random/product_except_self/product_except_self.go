// Package productexceptself
package productexceptself

func productExceptSelf(nums []int) []int {
	l := len(nums)
	left := make([]int, l)
	right := make([]int, l)

	product := 1
	for i, v := range nums {
		left[i] = product
		product = product * v
	}

	product = 1
	for i := l - 1; i >= 0; i-- {
		right[i] = product
		product = product * nums[i]
	}

	arr := make([]int, l)
	for i := range nums {
		arr[i] = left[i] * right[i]
	}

	return arr
}
