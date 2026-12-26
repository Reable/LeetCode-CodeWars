package tests

import (
	"golang/tasks"
	"testing"
)

func TestRemoveOuterParentheses1021(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "Example 1",
			input: "(()())(())",
			want:  "()()()",
		},
		{
			name:  "Example 2",
			input: "(()())(())(()(()))",
			want:  "()()()()(())",
		},
		{
			name:  "Example 3",
			input: "()()",
			want:  "",
		},
		{
			name:  "Single nested pair",
			input: "(())",
			want:  "()",
		},
		{
			name:  "Deep nesting",
			input: "((()))",
			want:  "(())",
		},
		{
			name:  "Multiple primitive groups",
			input: "()(())((()))",
			want:  "()(())",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.RemoveOuterParentheses1021(tt.input)

			if got != tt.want {
				t.Errorf(
					"RemoveOuterParentheses1021(%q) = %q, want %q",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}
