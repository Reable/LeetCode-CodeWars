package tests

import (
	"golang/tasks"
	"testing"
)

func TestMySqrt69(t *testing.T) {
	tests := []struct {
		name string
		x    int
		want int
	}{
		{
			name: "zero",
			x:    0,
			want: 0,
		},
		{
			name: "one",
			x:    1,
			want: 1,
		},
		{
			name: "two",
			x:    2,
			want: 1,
		},
		{
			name: "perfect square",
			x:    4,
			want: 2,
		},
		{
			name: "not perfect square",
			x:    8,
			want: 2,
		},
		{
			name: "perfect square 16",
			x:    16,
			want: 4,
		},
		{
			name: "not perfect square 20",
			x:    20,
			want: 4,
		},
		{
			name: "perfect square 100",
			x:    100,
			want: 10,
		},
		{
			name: "large number",
			x:    1000000000,
			want: 31622,
		},
		{
			name: "maximum int32",
			x:    2147483647,
			want: 46340,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.MySqrt69(tt.x)

			if got != tt.want {
				t.Errorf("MySqrt69(%d) = %d, want %d",
					tt.x, got, tt.want)
			}
		})
	}
}
