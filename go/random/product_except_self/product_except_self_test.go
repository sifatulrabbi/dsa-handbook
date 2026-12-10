package productexceptself

import (
	"slices"
	"testing"
)

func TestProductExceptSelf(t *testing.T) {
	cases := []struct {
		name string
		nums []int
		want []int
	}{
		{"positive example", []int{1, 2, 3, 4}, []int{24, 12, 8, 6}},
		{"mixed signs with one zero", []int{-1, 1, 0, -3, 3}, []int{0, 0, 9, 0, 0}},
		{"two zeros", []int{2, 0, 0, -3}, []int{0, 0, 0, 0}},
		{"zero first", []int{0, 2, -3}, []int{-6, 0, 0}},
		{"zero last", []int{-3, 2, 0}, []int{0, 0, -6}},
		{"minimum length and value bounds", []int{-30, 30}, []int{30, -30}},
		{"minimum length with two zeros", []int{0, 0}, []int{0, 0}},
		{"repeated values", []int{2, 2, 3}, []int{6, 6, 4}},
		{"all negative", []int{-1, -2, -3, -4}, []int{-24, -12, -8, -6}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := productExceptSelf(slices.Clone(tc.nums)); !slices.Equal(got, tc.want) {
				t.Errorf("productExceptSelf(%v) = %v, want %v", tc.nums, got, tc.want)
			}
		})
	}
}

func TestProductExceptSelfMaxLength(t *testing.T) {
	const size = 100_000
	nums := slices.Repeat([]int{1}, size)
	nums[size/2] = -30

	got := productExceptSelf(nums)
	if len(got) != size {
		t.Fatalf("output length = %d, want %d", len(got), size)
	}
	for i, value := range got {
		want := -30
		if i == size/2 {
			want = 1
		}
		if value != want {
			t.Fatalf("output[%d] = %d, want %d", i, value, want)
		}
	}
}
