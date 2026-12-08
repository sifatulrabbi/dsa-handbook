# 2. TapeEquilibrium

Given an array A containing N integers, split the array
at a single position into two non-empty contiguous parts.

Return the minimum absolute difference between the sums
of the two parts across all possible split positions.

## Constraints

- N ranges from 2 to 100,000.
- Elements range from -1,000 to 1,000.
- Neither partition can be empty.
- Original array order must be preserved.

## Example

Given A = [3, 1, 2, 4, 3]:

- [3] | [1, 2, 4, 3]: difference = 7
- [3, 1] | [2, 4, 3]: difference = 5
- [3, 1, 2] | [4, 3]: difference = 1
- [3, 1, 2, 4] | [3]: difference = 7

Return 1.

## Test Cases

| Input           | Expected |
| --------------- | -------- |
| [3, 1, 2, 4, 3] | 1        |
| [1, 2]          | 1        |
| [5, 5]          | 0        |
| [-3, -1, -2]    | 0        |
| [1, 2, 3, 4, 5] | 3        |
| [-1000, 1000]   | 2000     |
| [0, 0, 0]       | 0        |
| [5, -10, 5, 0]  | 0        |

## Implementation

```go
func Solution(A []int) int {
    // TODO
}
```

Source: https://app.codility.com/programmers/lessons/3-time_complexity/tape_equilibrium/
