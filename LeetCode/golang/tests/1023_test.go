package tests

import (
	"golang/tasks"
	"reflect"
	"testing"
)

func TestCamelMatch1023(t *testing.T) {
	tests := []struct {
		name    string
		queries []string
		pattern string
		want    []bool
	}{
		{
			name: "LeetCode Example 1",
			queries: []string{
				"FooBar",
				"FooBarTest",
				"FootBall",
				"FrameBuffer",
				"ForceFeedBack",
			},
			pattern: "FB",
			want:    []bool{true, false, true, true, false},
		},
		{
			name: "LeetCode Example 2",
			queries: []string{
				"FooBar",
				"FooBarTest",
				"FootBall",
				"FrameBuffer",
				"ForceFeedBack",
			},
			pattern: "FoBa",
			want:    []bool{true, false, true, false, false},
		},
		{
			name: "LeetCode Example 3",
			queries: []string{
				"FooBar",
				"FooBarTest",
				"FootBall",
				"FrameBuffer",
				"ForceFeedBack",
			},
			pattern: "FoBaT",
			want:    []bool{false, true, false, false, false},
		},
		{
			name:    "Empty pattern",
			queries: []string{"abc", "ABC", "aBc", ""},
			pattern: "",
			want:    []bool{true, false, false, true},
		},
		{
			name:    "Empty query",
			queries: []string{"", "abc", "ABC"},
			pattern: "A",
			want:    []bool{false, false, false},
		},
		{
			name:    "Single character",
			queries: []string{"A", "a", "Ab", "aA"},
			pattern: "A",
			want:    []bool{true, false, true, true},
		},
		{
			name:    "Extra uppercase letters",
			queries: []string{"FooBarX", "FooBar", "FooXBar"},
			pattern: "FB",
			want:    []bool{false, true, false},
		},
		{
			name:    "Missing pattern character",
			queries: []string{"Foo", "Bar", "FooBar"},
			pattern: "FB",
			want:    []bool{false, false, true},
		},
		{
			name:    "Lowercase characters between matches",
			queries: []string{"FoooBaaa", "FaBa", "FxxBxx"},
			pattern: "FB",
			want:    []bool{true, true, true},
		},
		{
			name:    "Empty queries",
			queries: []string{},
			pattern: "FB",
			want:    []bool{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.CamelMatch1023(tt.queries, tt.pattern)

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf(
					"CamelMatch1023(%v, %q) = %v, want %v",
					tt.queries,
					tt.pattern,
					got,
					tt.want,
				)
			}
		})
	}
}
