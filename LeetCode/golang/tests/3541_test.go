package tests

import (
	"golang/tasks"
	"testing"
)

func TestMaxFreqSum3541(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{
			name:  "Example 1",
			input: "successes",
			want:  6,
		},
		{
			name:  "Example 2",
			input: "aeiaeia",
			want:  3,
		},
		{
			name:  "Empty string",
			input: "",
			want:  0,
		},
		{
			name:  "Only vowels",
			input: "aaaaeii",
			want:  4,
		},
		{
			name:  "Only consonants",
			input: "bbbbbccdd",
			want:  5,
		},
		{
			name:  "Single character",
			input: "a",
			want:  1,
		},
		{
			name:  "Single consonant",
			input: "z",
			want:  1,
		},
		{
			name:  "Y is consonant",
			input: "yyyy",
			want:  4,
		},
		{
			name:  "Mixed vowels and consonants",
			input: "aabbccdde",
			want:  4,
		},
		{
			name:  "All unique characters",
			input: "abcdefghi",
			want:  2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.MaxFreqSum3541(tt.input)

			if got != tt.want {
				t.Errorf(
					"MaxFreqSum3541(%q) = %d, want %d",
					tt.input,
					got,
					tt.want,
				)
			}
		})
	}
}
