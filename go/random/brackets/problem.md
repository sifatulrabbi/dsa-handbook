# 4. Brackets

Given a string S containing only six characters:
'(', ')', '[', ']', '{', '}'.

Determine whether the brackets are properly nested.

A string is properly nested when:

- Every opening bracket has a matching closing bracket
  of the same type.
- Brackets are closed in the correct order.
- No opening or closing bracket remains unmatched.
- An empty string is considered valid.

Return 1 if the string is properly nested.
Otherwise, return 0.

## Constraints

- N ranges from 0 to 200,000.
- S contains only the six specified bracket characters.
- Original character order must be preserved.

## Test Cases

| Input      | Expected |
| ---------- | -------- |
| "{[()()]}" | 1        |
| "([)()]"   | 0        |
| "()[]{}"   | 1        |
| "((()))"   | 1        |
| "([)]"     | 0        |
| "([]{})"   | 1        |
| "((())"    | 0        |
| "())"      | 0        |
| ")("       | 0        |
| "("        | 0        |
| ")"        | 0        |
| ""         | 1        |

## Implementation

```go
func Solution(S string) int {
    // TODO
}
```

Target time complexity: O(N)
Target space complexity: O(N)

Source: https://app.codility.com/programmers/lessons/7-stacks_and_queues/brackets/
