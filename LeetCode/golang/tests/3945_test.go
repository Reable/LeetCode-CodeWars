package tests

import (
	"golang/tasks"
	"testing"
)

func TestDigitFrequencyScore3945(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{
			name: "single digit",
			n:    5,
			want: 5,
		},
		{
			name: "multiple different digits",
			n:    12345,
			want: 15,
		},
		{
			name: "repeated digits",
			n:    112233,
			want: 12,
		},
		{
			name: "all zeros",
			n:    0,
			want: 0,
		},
		{
			name: "only repeated ones",
			n:    11111,
			want: 5,
		},
		{
			name: "contains zeros",
			n:    102030,
			want: 6,
		},
		{
			name: "large number",
			n:    987654321,
			want: 45,
		},
		{
			name: "negative number",
			n:    -12345,
			want: 15,
		},
		{
			name: "negative number with repeated digits",
			n:    -112233,
			want: 12,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.DigitFrequencyScore3945(tt.n)

			if got != tt.want {
				t.Errorf(
					"DigitFrequencyScore3945(%d) = %d, want %d",
					tt.n,
					got,
					tt.want,
				)
			}
		})
	}
}
