package brackets

import (
	"strings"
	"testing"
)

func TestSolution(t *testing.T) {
	cases := []struct {
		name     string
		input    string
		expected int
	}{
		{"empty string", "", 1},
		{"parentheses pair", "()", 1},
		{"square bracket pair", "[]", 1},
		{"brace pair", "{}", 1},
		{"adjacent pairs of every type", "()[]{}", 1},
		{"nested pairs of one type", "((()))", 1},
		{"nested pairs of every type", "{[()()]}", 1},
		{"adjacent pairs inside parentheses", "([]{})", 1},
		{"consecutive nested groups", "[{}]({[]})", 1},
		{"incorrect closer inside a group", "([)()]", 0},
		{"crossed pairs with matching counts", "([)]", 0},
		{"unclosed outer pair", "((())", 0},
		{"extra closing bracket", "())", 0},
		{"closing bracket before its opener", ")(", 0},
		{"single opening parenthesis", "(", 0},
		{"single closing parenthesis", ")", 0},
		{"single opening square bracket", "[", 0},
		{"single closing square bracket", "]", 0},
		{"single opening brace", "{", 0},
		{"single closing brace", "}", 0},
		{"parenthesis closed by square bracket", "(]", 0},
		{"parenthesis closed by brace", "(}", 0},
		{"square bracket closed by parenthesis", "[)", 0},
		{"square bracket closed by brace", "[}", 0},
		{"brace closed by parenthesis", "{)", 0},
		{"brace closed by square bracket", "{]", 0},
		{"even length with unmatched openers", "(){{", 0},
		{"balanced suffix after an unmatched closer", "](){}", 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Solution(tc.input); got != tc.expected {
				t.Errorf("Solution(%q) = %d, want %d", tc.input, got, tc.expected)
			}
		})
	}
}

func TestSolutionMaxLength(t *testing.T) {
	const maxLength = 200_000
	deeplyNested := strings.Repeat("(", maxLength/2) + strings.Repeat(")", maxLength/2)
	adjacentPairs := strings.Repeat("()[]{}", maxLength/len("()[]{}")) + "()"

	cases := []struct {
		name     string
		input    string
		expected int
	}{
		{"valid nesting at maximum depth", deeplyNested, 1},
		{"valid adjacent pairs", adjacentPairs, 1},
		{"wrong final closing bracket", deeplyNested[:maxLength-1] + "]", 0},
		{"balanced counts with an unmatched leading closer", adjacentPairs[maxLength-1:] + adjacentPairs[:maxLength-1], 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.input) != maxLength {
				t.Fatalf("test input has length %d, want %d", len(tc.input), maxLength)
			}
			if got := Solution(tc.input); got != tc.expected {
				t.Errorf("Solution returned %d for %d characters, want %d", got, len(tc.input), tc.expected)
			}
		})
	}
}
