# 5. MaxProfit (Stock Trading)

Given an array A containing N integers, where A[i]
represents the price of a stock on day i, determine
the maximum possible profit from buying and selling
the stock once.

## Rules

- You must buy before you sell.
- You can perform at most one transaction.
- If no profitable transaction is possible, return 0.
- Return the maximum profit, not the buying or selling
  positions.

## Constraints

- N ranges from 0 to 400,000.
- Elements range from 0 to 200,000.
- Original array order must be preserved.

## Example

A = [23171, 21011, 21123, 21366, 21013, 21367]

- Buy on day 1 at 21011.
- Sell on day 5 at 21367.
- Maximum profit = 21367 - 21011 = 356.

Return 356.

## Test Cases

| Input                                      | Expected |
| ------------------------------------------ | -------- |
| [23171, 21011, 21123, 21366, 21013, 21367] | 356      |
| [7, 1, 5, 3, 6, 4]                         | 5        |
| [7, 6, 4, 3, 1]                            | 0        |
| [1, 2, 3, 4, 5]                            | 4        |
| [5, 2, 8, 1, 4]                            | 6        |
| [5, 5, 5]                                  | 0        |
| [2, 8, 1]                                  | 6        |
| [10, 1, 5, 0, 3]                           | 4        |
| [0, 200000]                                | 200000   |
| [200000, 0]                                | 0        |
| [10]                                       | 0        |
| []                                         | 0        |

## Implementation

```go
func Solution(A []int) int {
    // TODO
}
```

Target time complexity: O(N)
Target space complexity: O(1)

Source: https://app.codility.com/programmers/lessons/9-maximum_slice_problem/max_profit/
