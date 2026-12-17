package tests

import (
	"golang/tasks"
	"testing"
)

func TestCustomSortString791(t *testing.T) {
	tests := []struct {
		name  string
		order string
		s     string
		want  string
	}{
		{
			name:  "Example 1",
			order: "cba",
			s:     "abcd",
			want:  "cbad",
		},
		{
			name:  "Example 2",
			order: "bcafg",
			s:     "abcd",
			want:  "bcad",
		},
		{
			name:  "Repeated characters",
			order: "abc",
			s:     "aaabbbccc",
			want:  "aaabbbccc",
		},
		{
			name:  "Characters not in order",
			order: "abc",
			s:     "xyzabc",
			want:  "abcxyz",
		},
		{
			name:  "Empty order",
			order: "",
			s:     "abc",
			want:  "abc",
		},
		{
			name:  "Empty string",
			order: "abc",
			s:     "",
			want:  "",
		},
		{
			name:  "Both empty",
			order: "",
			s:     "",
			want:  "",
		},
		{
			name:  "Single character",
			order: "a",
			s:     "aaaa",
			want:  "aaaa",
		},
		{
			name:  "Order contains absent characters",
			order: "xyzabc",
			s:     "abc",
			want:  "abc",
		},
		{
			name:  "Mixed repeated characters",
			order: "zyx",
			s:     "xxxyyyzzzwww",
			want:  "zzzyyyxxxwww",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.СustomSortString791(tt.order, tt.s)

			if got != tt.want {
				t.Errorf(
					"СustomSortString791(%q, %q) = %q, want %q",
					tt.order,
					tt.s,
					got,
					tt.want,
				)
			}
		})
	}
}
