package tests

import (
	"golang/tasks"
	"testing"
)

func TestArrangeCoins(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{name: "zero coins", n: 0, want: 0},
		{name: "one coin", n: 1, want: 1},
		{name: "two coins", n: 2, want: 1},
		{name: "three coins", n: 3, want: 2},
		{name: "eight coins", n: 8, want: 3},
		{name: "six coins", n: 6, want: 3},
		{name: "ten coins", n: 10, want: 4},
		{name: "fifteen coins", n: 15, want: 5},
		{name: "sixteen coins", n: 16, want: 5},
		{name: "large number", n: 1000000, want: 1413},
		{name: "maximum int32", n: 2147483647, want: 65535},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.ArrangeCoins441(tt.n)

			if got != tt.want {
				t.Errorf("arrangeCoins(%d) = %d, want %d",
					tt.n, got, tt.want)
			}
		})
	}
}
