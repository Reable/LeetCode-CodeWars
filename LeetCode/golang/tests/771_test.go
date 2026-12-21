package tests

import (
	"golang/tasks"
	"testing"
)

func TestNumJewelsInStones771(t *testing.T) {
	tests := []struct {
		name   string
		jewels string
		stones string
		want   int
	}{
		{
			name:   "Example 1",
			jewels: "aA",
			stones: "aAAbbbb",
			want:   3,
		},
		{
			name:   "Example 2",
			jewels: "z",
			stones: "ZZ",
			want:   0,
		},
		{
			name:   "No stones",
			jewels: "abc",
			stones: "",
			want:   0,
		},
		{
			name:   "No jewels",
			jewels: "",
			stones: "abc",
			want:   0,
		},
		{
			name:   "All stones are jewels",
			jewels: "abc",
			stones: "abcabc",
			want:   6,
		},
		{
			name:   "No matching characters",
			jewels: "abc",
			stones: "xyz",
			want:   0,
		},
		{
			name:   "Duplicate jewels",
			jewels: "aab",
			stones: "aaabb",
			want:   5,
		},
		{
			name:   "Unicode characters",
			jewels: "аб",
			stones: "абвга",
			want:   3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.NumJewelsInStones771(tt.jewels, tt.stones)

			if got != tt.want {
				t.Errorf(
					"NumJewelsInStones771(%q, %q) = %d; want %d",
					tt.jewels,
					tt.stones,
					got,
					tt.want,
				)
			}
		})
	}
}
