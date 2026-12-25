package tests

import (
	"golang/tasks"
	"testing"
)

func buildList234(values []int) *tasks.ListNode {
	if len(values) == 0 {
		return nil
	}

	head := &tasks.ListNode{Val: values[0]}
	curr := head

	for _, v := range values[1:] {
		curr.Next = &tasks.ListNode{Val: v}
		curr = curr.Next
	}

	return head
}

func TestIsPalindrome(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  bool
	}{
		{
			name:  "empty list",
			input: []int{},
			want:  true,
		},
		{
			name:  "single element",
			input: []int{1},
			want:  true,
		},
		{
			name:  "two equal elements",
			input: []int{1, 1},
			want:  true,
		},
		{
			name:  "two different elements",
			input: []int{1, 2},
			want:  false,
		},
		{
			name:  "odd palindrome",
			input: []int{1, 2, 3, 2, 1},
			want:  true,
		},
		{
			name:  "even palindrome",
			input: []int{1, 2, 2, 1},
			want:  true,
		},
		{
			name:  "odd non palindrome",
			input: []int{1, 2, 3, 4, 1},
			want:  false,
		},
		{
			name:  "even non palindrome",
			input: []int{1, 0, 3, 4, 0, 1},
			want:  false,
		},
		{
			name:  "all equal elements",
			input: []int{5, 5, 5, 5, 5, 5},
			want:  true,
		},
		{
			name:  "negative values",
			input: []int{-1, 2, -1},
			want:  true,
		},
		{
			name:  "zero values",
			input: []int{0, 0, 0, 0},
			want:  true,
		},
		{
			name:  "large values",
			input: []int{100000, 200000, 100000},
			want:  true,
		},
	}

	implementations := []struct {
		name string
		fn   func(*tasks.ListNode) bool
	}{
		{"v1_stack", tasks.IsPalindrome234_v1},
		{"v2_two_pointers", tasks.IsPalindrome234_v2},
	}

	for _, impl := range implementations {
		t.Run(impl.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					head := buildList234(tt.input)

					got := impl.fn(head)

					if got != tt.want {
						t.Errorf(
							"IsPalindrome(%v) = %v, want %v",
							tt.input,
							got,
							tt.want,
						)
					}
				})
			}
		})
	}
}
