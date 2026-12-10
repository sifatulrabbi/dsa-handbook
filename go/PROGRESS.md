# DSA practice progress

Statuses for independent, assisted, and internalized work come from the handoff. Local tests verify the checked-in code. Space complexity below excludes the input and returned result.

| Problem | Difficulty | Status | Time / extra space | Observation or next attempt |
| --- | --- | --- | --- | --- |
| [MissingInteger](https://app.codility.com/programmers/lessons/4-counting_elements/missing_integer/) | Easy | Solved locally, independence unconfirmed | `O(n)` / `O(n)` | Reconstruct once from memory. |
| [TapeEquilibrium](https://app.codility.com/programmers/lessons/3-time_complexity/tape_equilibrium/) | Easy | Internalized | `O(n)` / `O(1)` | Keep in rotation for timed recall. |
| [PassingCars](https://app.codility.com/programmers/lessons/5-prefix_sums/passing_cars/) | Easy | Internalized | `O(n)` / `O(1)` | Independently reconstructed, per handoff. |
| [Valid Anagram](https://leetcode.com/problems/valid-anagram/) | Easy | Independent, per handoff | `O(n)` / `O(k)` for `k` distinct characters | No checked-in Go solution. |
| [Brackets](https://app.codility.com/programmers/lessons/7-stacks_and_queues/brackets/) | Easy | Assisted | `O(n)` / `O(n)` | Retry from scratch and check empty input, unmatched closers, and leftover openers. |
| [MaxProfit](https://app.codility.com/programmers/lessons/9-maximum_slice_problem/max_profit/) | Easy | Solved locally, independence unconfirmed | `O(n)` / `O(1)` | Explain what each variable tracks during the scan and whether each is necessary. |
| [Product of Array Except Self](https://leetcode.com/problems/product-of-array-except-self/) | Medium | Assisted | `O(n)` / `O(n)` | First attempt was independently written and quadratic. The linear version passes the Go tests. Re-derive the two passes without notes before trying the constant-extra-space follow-up. [Local exercise](random/product_except_self/problem.md) |
