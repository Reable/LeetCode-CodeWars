package tests

import (
	"golang/tasks"
	"testing"
)

func TestShortestCompletingWord(t *testing.T) {
	tests := []struct {
		name         string
		licensePlate string
		words        []string
		want         string
	}{
		{
			name:         "LeetCode example 1",
			licensePlate: "1s3 PSt",
			words:        []string{"step", "steps", "stripe", "stepple"},
			want:         "steps",
		},
		{
			name:         "LeetCode example 2",
			licensePlate: "1s3 456",
			words:        []string{"looks", "pest", "stew", "show"},
			want:         "pest",
		},
		{
			name:         "LeetCode example 3",
			licensePlate: "Ah71752",
			words:        []string{"suggest", "letter", "of", "husband", "easy", "education", "drug", "prevent", "writer", "old"},
			want:         "husband",
		},
		{
			name:         "Case insensitive",
			licensePlate: "ABC",
			words:        []string{"abc", "bca", "cab", "abcd"},
			want:         "abc",
		},
		{
			name:         "Repeated letters",
			licensePlate: "aabb",
			words:        []string{"ab", "aab", "abb", "aabb", "aaabb"},
			want:         "aabb",
		},
		{
			name:         "Repeated letters in word",
			licensePlate: "aaa",
			words:        []string{"a", "aa", "aaa", "aaaa"},
			want:         "aaa",
		},
		{
			name:         "Choose shortest word",
			licensePlate: "abc",
			words:        []string{"abcdefgh", "abcde", "abc", "abcdef"},
			want:         "abc",
		},
		{
			name:         "Ignore numbers and spaces",
			licensePlate: "1a2 b3",
			words:        []string{"ab", "abc", "ba", "aabb"},
			want:         "ab",
		},
		{
			name:         "No unnecessary letters required",
			licensePlate: "123",
			words:        []string{"hello", "world", "go"},
			want:         "go",
		},
		{
			name:         "Uppercase word",
			licensePlate: "ABC",
			words:        []string{"ABC", "abcd", "xyz"},
			want:         "ABC",
		},
		{
			name:         "Skip longer words after finding answer",
			licensePlate: "cat",
			words:        []string{"catalog", "cat", "catch", "category"},
			want:         "cat",
		},
		{
			name:         "Letters with different frequencies",
			licensePlate: "aabc",
			words:        []string{"abc", "aabc", "aaabc", "abcc"},
			want:         "aabc",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.ShortestCompletingWord748(tt.licensePlate, tt.words)

			if got != tt.want {
				t.Errorf(
					"shortestCompletingWord(%q, %v) = %q, want %q",
					tt.licensePlate,
					tt.words,
					got,
					tt.want,
				)
			}
		})
	}
}
