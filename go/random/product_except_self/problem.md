# 238. Product of Array Except Self

Medium · [Original problem on LeetCode](https://leetcode.com/problems/product-of-array-except-self/)

Given `nums`, return a slice of the same length. At each index `i`, place the product of the elements at every other index. The algorithm must run in `O(n)` time and use no division.

| Input               | Expected output   |
| ------------------- | ----------------- |
| `[1, 2, 3, 4]`      | `[24, 12, 8, 6]`  |
| `[-1, 1, 0, -3, 3]` | `[0, 0, 9, 0, 0]` |
| `[2, 0, 0, -3]`     | `[0, 0, 0, 0]`    |

The input contains 2 to 100,000 elements, each between −30 and 30 inclusive. The product of any prefix or suffix and each output value fit in a signed 32-bit integer.

After the first solution passes, try using `O(1)` extra space. The returned slice is excluded from that count.

From `go/`, run `go test ./random/product_except_self`.
