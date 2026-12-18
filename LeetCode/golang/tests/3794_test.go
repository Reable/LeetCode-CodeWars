package tests

import (
	"golang/tasks"
	"testing"
)

func TestReversePrefix3794(t *testing.T) {
	tests := []struct {
		name string
		s    string
		k    int
		want string
	}{
		{
			name: "Example 1",
			s:    "abcd",
			k:    2,
			want: "bacd",
		},
		{
			name: "Example 2",
			s:    "xyz",
			k:    3,
			want: "zyx",
		},
		{
			name: "Single character prefix",
			s:    "abcdef",
			k:    1,
			want: "abcdef",
		},
		{
			name: "Full string reversal",
			s:    "abcdef",
			k:    6,
			want: "fedcba",
		},
		{
			name: "Odd prefix",
			s:    "abcdefg",
			k:    5,
			want: "edcbafg",
		},
		{
			name: "Even prefix",
			s:    "abcdef",
			k:    4,
			want: "dcbaef",
		},
		{
			name: "Repeated characters",
			s:    "aaabbb",
			k:    4,
			want: "baaabb",
		},
		{
			name: "Empty string",
			s:    "",
			k:    0,
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.ReversePrefix3794(tt.s, tt.k)

			if got != tt.want {
				t.Errorf("ReversePrefix3794(%q, %d) = %q, want %q",
					tt.s, tt.k, got, tt.want)
			}
		})
	}
}
