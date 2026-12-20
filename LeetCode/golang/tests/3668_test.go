package tests

import (
	"golang/tasks"
	"reflect"
	"testing"
)

func TestRecoverOrder3668(t *testing.T) {
	tests := []struct {
		name    string
		order   []int
		friends []int
		want    []int
	}{
		{
			name:    "basic case",
			order:   []int{1, 2, 3, 4, 5},
			friends: []int{2, 4},
			want:    []int{2, 4},
		},
		{
			name:    "preserve order",
			order:   []int{5, 3, 1, 4, 2},
			friends: []int{2, 5, 4},
			want:    []int{5, 4, 2},
		},
		{
			name:    "no matching elements",
			order:   []int{1, 2, 3},
			friends: []int{4, 5, 6},
			want:    []int{},
		},
		{
			name:    "all elements match",
			order:   []int{1, 2, 3},
			friends: []int{1, 2, 3},
			want:    []int{1, 2, 3},
		},
		{
			name:    "empty order",
			order:   []int{},
			friends: []int{1, 2, 3},
			want:    []int{},
		},
		{
			name:    "empty friends",
			order:   []int{1, 2, 3},
			friends: []int{},
			want:    []int{},
		},
		{
			name:    "both empty",
			order:   []int{},
			friends: []int{},
			want:    []int{},
		},
		{
			name:    "duplicate elements in friends",
			order:   []int{1, 2, 3, 4},
			friends: []int{2, 2, 3, 3},
			want:    []int{2, 3},
		},
		{
			name:    "duplicate elements in order",
			order:   []int{1, 2, 2, 3, 2},
			friends: []int{2, 3},
			want:    []int{2, 2, 3, 2},
		},
		{
			name:    "negative numbers",
			order:   []int{-3, -2, 0, 1},
			friends: []int{-2, 0},
			want:    []int{-2, 0},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.RecoverOrder3668(tt.order, tt.friends)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RecoverOrder3668() = %v, want %v", got, tt.want)
			}
		})
	}
}
