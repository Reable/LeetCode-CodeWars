package tests

import (
	"golang/tasks"
	"testing"
)

func TestDistributeCandies575(t *testing.T) {
	tests := []struct {
		name     string
		input    []int
		expected int
	}{
		{
			name:     "Example 1",
			input:    []int{1, 1, 2, 2, 3, 3},
			expected: 3,
		},
		{
			name:     "Example 2",
			input:    []int{1, 1, 2, 3},
			expected: 2,
		},
		{
			name:     "Only one unique type",
			input:    []int{6, 6, 6, 6},
			expected: 1,
		},
		{
			name:     "All unique types",
			input:    []int{1, 2, 3, 4},
			expected: 2,
		},
		{
			name:     "More unique types than allowed",
			input:    []int{1, 2, 3, 4, 5, 6},
			expected: 3,
		},
		{
			name:     "Negative candy types",
			input:    []int{-1, -1, -2, -3},
			expected: 2,
		},
		{
			name:     "Empty input",
			input:    []int{},
			expected: 0,
		},
		{
			name:     "Two candies with same type",
			input:    []int{5, 5},
			expected: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.DistributeCandies575(tt.input)

			if got != tt.expected {
				t.Errorf(
					"DistributeCandies575(%v) = %d; want %d",
					tt.input,
					got,
					tt.expected,
				)
			}
		})
	}
}
