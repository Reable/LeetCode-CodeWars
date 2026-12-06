package tests

import (
	"golang/tasks"
	"testing"
)

func TestFindPoisonedDuration(t *testing.T) {
	tests := []struct {
		name       string
		timeSeries []int
		duration   int
		want       int
	}{
		{
			name:       "empty time series",
			timeSeries: []int{},
			duration:   3,
			want:       0,
		},
		{
			name:       "single attack",
			timeSeries: []int{1},
			duration:   3,
			want:       3,
		},
		{
			name:       "two overlapping attacks",
			timeSeries: []int{1, 2},
			duration:   3,
			want:       4,
		},
		{
			name:       "two non-overlapping attacks",
			timeSeries: []int{1, 5},
			duration:   3,
			want:       6,
		},
		{
			name:       "attacks exactly at expiration",
			timeSeries: []int{1, 4},
			duration:   3,
			want:       6,
		},
		{
			name:       "multiple overlapping attacks",
			timeSeries: []int{1, 2, 3},
			duration:   3,
			want:       5,
		},
		{
			name:       "multiple non-overlapping attacks",
			timeSeries: []int{1, 5, 10},
			duration:   3,
			want:       9,
		},
		{
			name:       "mixed overlapping and non-overlapping",
			timeSeries: []int{1, 2, 7, 8},
			duration:   3,
			want:       8,
		},
		{
			name:       "duration is one",
			timeSeries: []int{1, 2, 3, 4},
			duration:   1,
			want:       4,
		},
		{
			name:       "large gaps",
			timeSeries: []int{1, 100, 200},
			duration:   10,
			want:       30,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.FindPoisonedDuration495(tt.timeSeries, tt.duration)

			if got != tt.want {
				t.Errorf("findPoisonedDuration(%v, %d) = %d, want %d",
					tt.timeSeries, tt.duration, got, tt.want)
			}
		})
	}
}
