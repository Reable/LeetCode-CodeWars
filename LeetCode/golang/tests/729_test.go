package tests

import (
	"golang/tasks"
	"testing"
)

func TestMyCalendar729(t *testing.T) {
	tests := []struct {
		name     string
		bookings [][]int
		want     []bool
	}{
		{
			name: "basic example",
			bookings: [][]int{
				{10, 20},
				{15, 25},
				{20, 30},
			},
			want: []bool{true, false, true},
		},
		{
			name: "non overlapping intervals",
			bookings: [][]int{
				{10, 20},
				{20, 30},
				{30, 40},
				{40, 50},
			},
			want: []bool{true, true, true, true},
		},
		{
			name: "fully overlapping",
			bookings: [][]int{
				{10, 30},
				{10, 20},
				{10, 40},
				{10, 30},
			},
			want: []bool{true, false, false, false},
		},
		{
			name: "new interval contains existing",
			bookings: [][]int{
				{15, 20},
				{10, 25},
			},
			want: []bool{true, false},
		},
		{
			name: "existing interval contains new",
			bookings: [][]int{
				{10, 30},
				{15, 20},
			},
			want: []bool{true, false},
		},
		{
			name: "overlap from left",
			bookings: [][]int{
				{20, 30},
				{10, 25},
			},
			want: []bool{true, false},
		},
		{
			name: "overlap from right",
			bookings: [][]int{
				{10, 20},
				{15, 25},
			},
			want: []bool{true, false},
		},
		{
			name: "insert before existing",
			bookings: [][]int{
				{20, 30},
				{5, 10},
			},
			want: []bool{true, true},
		},
		{
			name: "insert between existing",
			bookings: [][]int{
				{10, 20},
				{30, 40},
				{20, 30},
			},
			want: []bool{true, true, true},
		},
		{
			name: "insert after existing",
			bookings: [][]int{
				{10, 20},
				{30, 40},
				{40, 50},
			},
			want: []bool{true, true, true},
		},
		{
			name: "negative values",
			bookings: [][]int{
				{-20, -10},
				{-10, 0},
				{-15, -5},
			},
			want: []bool{true, true, false},
		},
		{
			name: "multiple bookings with conflicts",
			bookings: [][]int{
				{10, 20},
				{30, 40},
				{15, 25},
				{20, 30},
				{35, 45},
				{5, 10},
				{40, 50},
			},
			want: []bool{true, true, false, true, false, true, true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calendar := tasks.Constructor729()

			for i, booking := range tt.bookings {
				got := calendar.Book729(booking[0], booking[1])

				if got != tt.want[i] {
					t.Errorf(
						"Book729(%d, %d) = %v, want %v",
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

func TestConstructor729(t *testing.T) {
	calendar := tasks.Constructor729()

	if len(calendar.BookTime) != 0 {
		t.Errorf("expected empty calendar, got %v", calendar.BookTime)
	}
}
