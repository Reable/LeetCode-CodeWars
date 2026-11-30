package tests

import (
	"golang/tasks"
	"reflect"
	"testing"
)

func TestFindRestaurant599(t *testing.T) {
	tests := []struct {
		name  string
		list1 []string
		list2 []string
		want  []string
	}{
		{
			name:  "single common restaurant",
			list1: []string{"Shogun"},
			list2: []string{"Shogun"},
			want:  []string{"Shogun"},
		},
		{
			name:  "multiple common restaurants",
			list1: []string{"A", "B", "C"},
			list2: []string{"C", "B", "A"},
			want:  []string{"C", "B", "A"},
		},
		{
			name:  "multiple restaurants with minimum index sum",
			list1: []string{"A", "B", "C", "D"},
			list2: []string{"D", "C", "B", "A"},
			want:  []string{"D", "C", "B", "A"},
		},
		{
			name:  "no common restaurants",
			list1: []string{"A", "B"},
			list2: []string{"C", "D"},
			want:  []string{},
		},
		{
			name:  "common restaurant at different indexes",
			list1: []string{"A", "B", "C"},
			list2: []string{"C", "A", "B"},
			want:  []string{"A"},
		},
		{
			name:  "empty first list",
			list1: []string{},
			list2: []string{"A", "B"},
			want:  []string{},
		},
		{
			name:  "empty second list",
			list1: []string{"A", "B"},
			list2: []string{},
			want:  []string{},
		},
		{
			name:  "both lists empty",
			list1: []string{},
			list2: []string{},
			want:  []string{},
		},
		{
			name:  "minimum index is zero",
			list1: []string{"A", "B", "C"},
			list2: []string{"A", "C", "B"},
			want:  []string{"A"},
		},
		{
			name: "classic leetcode example",
			list1: []string{
				"Shogun",
				"Tapioca Express",
				"Burger King",
				"KFC",
			},
			list2: []string{
				"Piatti",
				"The Grill at Torrey Pines",
				"Hungry Hunter Steakhouse",
				"Shogun",
			},
			want: []string{"Shogun"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.FindRestaurant599(tt.list1, tt.list2)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"FindRestaurant599() = %v, want %v",
					got,
					tt.want,
				)
			}
		})
	}
}
