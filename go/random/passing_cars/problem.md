# 3. PassingCars

Given an array A containing only zeros and ones, each
element represents a car travelling on a road.

- 0 represents a car travelling east.
- 1 represents a car travelling west.

Two cars at positions P and Q form a passing pair when:

- P < Q
- A[P] == 0
- A[Q] == 1

Return the total number of passing pairs.

If the count exceeds 1,000,000,000, return -1.

## Constraints

- N ranges from 1 to 100,000.
- Elements are either 0 or 1.
- Original array order must be preserved.

## Example

Given A = [0, 1, 0, 1, 1]:

Passing pairs:

- (0, 1)
- (0, 3)
- (0, 4)
- (2, 3)
- (2, 4)

Return 5.

## Test Cases

| Input                                | Expected |
| ------------------------------------ | -------- |
| [0, 1, 0, 1, 1]                      | 5        |
| [0, 1]                               | 1        |
| [1, 0]                               | 0        |
| [0, 0, 1, 1]                         | 4        |
| [1, 1, 1]                            | 0        |
| [0, 1, 0, 1]                         | 3        |
| [0]                                  | 0        |
| [0, 0, 1, 0, 1]                      | 5        |
| [1, 0, 1, 0]                         | 1        |
| 50,000 zeros followed by 50,000 ones | -1       |

## Implementation

```go
func Solution(A []int) int {
    // TODO
}
```

Source: https://app.codility.com/programmers/lessons/5-prefix_sums/passing_cars/
