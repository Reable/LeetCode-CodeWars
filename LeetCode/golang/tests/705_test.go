package tests

import (
	"golang/tasks"
	"testing"
)

func TestMyHashSet705(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, set *tasks.MyHashSet705)
	}{
		{
			name: "add and contains",
			run: func(t *testing.T, set *tasks.MyHashSet705) {
				set.Add705(5)

				if !set.Contains705(5) {
					t.Error("expected 5 to exist")
				}
			},
		},
		{
			name: "remove element",
			run: func(t *testing.T, set *tasks.MyHashSet705) {
				set.Add705(10)
				set.Remove705(10)

				if set.Contains705(10) {
					t.Error("expected 10 to be removed")
				}
			},
		},
		{
			name: "add duplicate",
			run: func(t *testing.T, set *tasks.MyHashSet705) {
				set.Add705(5)
				set.Add705(5)

				if len(set.Storage[5]) != 1 {
					t.Errorf("expected one element, got %d",
						len(set.Storage[5]))
				}
			},
		},
		{
			name: "handle collision",
			run: func(t *testing.T, set *tasks.MyHashSet705) {
				set.Add705(1)
				set.Add705(11)
				set.Add705(21)

				for _, key := range []int{1, 11, 21} {
					if !set.Contains705(key) {
						t.Errorf("expected %d to exist", key)
					}
				}
			},
		},
		{
			name: "remove element with collision",
			run: func(t *testing.T, set *tasks.MyHashSet705) {
				set.Add705(1)
				set.Add705(11)
				set.Add705(21)

				set.Remove705(11)

				if set.Contains705(11) {
					t.Error("expected 11 to be removed")
				}

				if !set.Contains705(1) {
					t.Error("expected 1 to remain")
				}

				if !set.Contains705(21) {
					t.Error("expected 21 to remain")
				}
			},
		},
		{
			name: "remove nonexistent element",
			run: func(t *testing.T, set *tasks.MyHashSet705) {
				set.Add705(5)
				set.Remove705(10)

				if !set.Contains705(5) {
					t.Error("expected 5 to remain")
				}
			},
		},
		{
			name: "remove first element in bucket",
			run: func(t *testing.T, set *tasks.MyHashSet705) {
				set.Add705(1)
				set.Add705(11)
				set.Add705(21)

				set.Remove705(1)

				if set.Contains705(1) {
					t.Error("expected 1 to be removed")
				}

				if !set.Contains705(11) || !set.Contains705(21) {
					t.Error("other elements should remain")
				}
			},
		},
		{
			name: "remove last element in bucket",
			run: func(t *testing.T, set *tasks.MyHashSet705) {
				set.Add705(1)
				set.Add705(11)
				set.Add705(21)

				set.Remove705(21)

				if set.Contains705(21) {
					t.Error("expected 21 to be removed")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			set := tasks.Constructor705()
			tt.run(t, &set)
		})
	}
}
