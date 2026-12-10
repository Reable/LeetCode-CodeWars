package tests

import (
	"golang/tasks"
	"testing"
)

func TestIsPerfectSquare(t *testing.T) {
	tests := []struct {
		name string
		num  int
		want bool
	}{
		{name: "zero", num: 0, want: true},
		{name: "one", num: 1, want: true},
		{name: "perfect square", num: 16, want: true},
		{name: "perfect square 25", num: 25, want: true},
		{name: "perfect square 100", num: 100, want: true},
		{name: "large perfect square", num: 1000000, want: true},
		{name: "not perfect square", num: 14, want: false},
		{name: "not perfect square 26", num: 26, want: false},
		{name: "negative number", num: -4, want: false},
		{name: "large non perfect square", num: 999999, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.IsPerfectSquare367(tt.num)

			if got != tt.want {
				t.Errorf("isPerfectSquare(%d) = %v, want %v",
					tt.num, got, tt.want)
			}
		})
	}
}
