// Package brackets
package brackets

func Solution(S string) int {
	pairs := map[byte]byte{
		'}': '{',
		']': '[',
		')': '(',
	}

	if len(S) < 1 {
		return 1
	}
	if len(S) < 2 {
		return 0
	}

	stack := []byte{}
	for i := 0; i < len(S); i++ {
		v := S[i]
		if v == '{' || v == '[' || v == '(' {
			stack = append(stack, v)
			continue
		}

		if v == '}' || v == ']' || v == ')' {
			if len(stack) < 1 {
				return 0
			}

			last := stack[len(stack)-1]
			if last != pairs[v] {
				return 0
			}
			stack = stack[:len(stack)-1]
		}
	}

	if len(stack) > 0 {
		return 0
	}

	return 1
}
