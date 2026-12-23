package tests

import (
	"golang/tasks"
	"reflect"
	"testing"
)

func TestDailyTemperatures739(t *testing.T) {
	tests := []struct {
		name         string
		temperatures []int
		want         []int
	}{
		{
			name:         "LeetCode example",
			temperatures: []int{73, 74, 75, 71, 69, 72, 76, 73},
			want:         []int{1, 1, 4, 2, 1, 1, 0, 0},
		},
		{
			name:         "All increasing",
			temperatures: []int{30, 40, 50, 60},
			want:         []int{1, 1, 1, 0},
		},
		{
			name:         "All decreasing",
			temperatures: []int{60, 50, 40, 30},
			want:         []int{0, 0, 0, 0},
		},
		{
			name:         "All equal",
			temperatures: []int{30, 30, 30, 30},
			want:         []int{0, 0, 0, 0},
		},
		{
			name:         "Single element",
			temperatures: []int{30},
			want:         []int{0},
		},
		{
			name:         "Empty array",
			temperatures: []int{},
			want:         []int{},
		},
		{
			name:         "Two elements increasing",
			temperatures: []int{30, 40},
			want:         []int{1, 0},
		},
		{
			name:         "Two elements decreasing",
			temperatures: []int{40, 30},
			want:         []int{0, 0},
		},
		{
			name:         "Repeated temperatures",
			temperatures: []int{30, 40, 40, 50},
			want:         []int{1, 2, 1, 0},
		},
		{
			name:         "Mixed temperatures",
			temperatures: []int{50, 40, 60, 30, 70},
			want:         []int{2, 1, 2, 1, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.DailyTemperatures739(tt.temperatures)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("DailyTemperatures739(%v) = %v, want %v",
					tt.temperatures, got, tt.want)
			}
		})
	}
}
