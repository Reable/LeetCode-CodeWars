package tests

import (
	"golang/tasks"
	"testing"
)

func TestFirstMatchingIndex3884(t *testing.T) {
	tests := []struct {
		name string
		s    string
		want int
	}{
		{
			name: "matching first and last characters",
			s:    "abcda",
			want: 0,
		},
		{
			name: "matching characters in the middle",
			s:    "abca",
			want: 0,
		},
		{
			name: "matching characters after first iteration",
			s:    "abccba",
			want: 0,
		},
		{
			name: "no matching characters",
			s:    "abcd",
			want: -1,
		},
		{
			name: "single character",
			s:    "a",
			want: 0,
		},
		{
			name: "empty string",
			s:    "",
			want: -1,
		},
		{
			name: "two matching characters",
			s:    "aa",
			want: 0,
		},
		{
			name: "two different characters",
			s:    "ab",
			want: -1,
		},
		{
			name: "odd length with center character",
			s:    "abcde",
			want: 2,
		},
		{
			name: "even length with inner match",
			s:    "abcc",
			want: -1,
		},
		{
			name: "multiple matching pairs",
			s:    "abca",
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.FirstMatchingIndex3884(tt.s)
			if got != tt.want {
				t.Errorf(
					"FirstMatchingIndex3884(%q) = %d, want %d",
					tt.s,
					got,
					tt.want,
				)
			}
		})
	}
}
