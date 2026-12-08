package tests

import (
	"golang/tasks"
	"testing"
)

func TestMyCalendarTwo731(t *testing.T) {
	tests := []struct {
		name     string
		bookings [][]int
		want     []bool
	}{
		{
			name: "leetcode example",
			bookings: [][]int{
				{10, 20},
				{50, 60},
				{10, 40},
				{5, 15},
				{5, 10},
				{25, 55},
			},
			want: []bool{true, true, true, false, true, true},
		},
		{
			name: "triple booking rejected",
			bookings: [][]int{
				{10, 20},
				{15, 25},
				{18, 30},
			},
			want: []bool{true, true, false},
		},
		{
			name: "touching boundaries",
			bookings: [][]int{
				{10, 20},
				{20, 30},
				{30, 40},
				{15, 20},
			},
			want: []bool{true, true, true, true},
		},
		{
			name: "nested intervals",
			bookings: [][]int{
				{10, 50},
				{20, 40},
				{25, 35},
			},
			want: []bool{true, true, false},
		},
		{
			name: "multiple overlaps",
			bookings: [][]int{
				{10, 20},
				{30, 40},
				{15, 35},
				{18, 32},
			},
			want: []bool{true, true, true, false},
		},
		{
			name: "disjoint intervals",
			bookings: [][]int{
				{1, 5},
				{6, 10},
				{11, 15},
				{16, 20},
			},
			want: []bool{true, true, true, true},
		},
		{
			name: "same interval",
			bookings: [][]int{
				{10, 20},
				{10, 20},
				{10, 20},
			},
			want: []bool{true, true, false},
		},
		{
			name: "partial overlap with double booking",
			bookings: [][]int{
				{10, 30},
				{20, 40},
				{25, 35},
			},
			want: []bool{true, true, false},
		},
		{
			name: "negative values",
			bookings: [][]int{
				{-20, -10},
				{-15, -5},
				{-12, -8},
				{-10, 0},
			},
			want: []bool{true, true, false, true},
		},
		{
			name: "rejected booking does not modify calendar",
			bookings: [][]int{
				{10, 20},
				{15, 25},
				{18, 22},
				{20, 30},
				{25, 35},
			},
			want: []bool{true, true, false, true, true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calendar := tasks.Constructor731()

			for i, booking := range tt.bookings {
				got := calendar.Book731(booking[0], booking[1])

				if got != tt.want[i] {
					t.Errorf(
						"Book731(%d, %d) = %v, want %v",
						booking[0],
						booking[1],
						got,
						tt.want[i],
					)
				}
			}
		})
	}
}

func TestConstructor731(t *testing.T) {
	calendar := tasks.Constructor731()

	if len(calendar.Books) != 0 {
		t.Errorf("expected empty books, got %v", calendar.Books)
	}

	if len(calendar.Overlaps) != 0 {
		t.Errorf("expected empty overlaps, got %v", calendar.Overlaps)
	}
}
