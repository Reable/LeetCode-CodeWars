package tests

import (
	"golang/tasks"
	"testing"
)

func TestCountNodes222(t *testing.T) {
	tests := []struct {
		name string
		root *tasks.TreeNode222
		want int
	}{
		{
			name: "empty tree",
			root: nil,
			want: 0,
		},
		{
			name: "single node",
			root: &tasks.TreeNode222{Val: 1},
			want: 1,
		},
		{
			name: "two nodes",
			root: &tasks.TreeNode222{
				Val:  1,
				Left: &tasks.TreeNode222{Val: 2},
			},
			want: 2,
		},
		{
			name: "three nodes",
			root: &tasks.TreeNode222{
				Val:   1,
				Left:  &tasks.TreeNode222{Val: 2},
				Right: &tasks.TreeNode222{Val: 3},
			},
			want: 3,
		},
		{
			name: "perfect binary tree",
			root: &tasks.TreeNode222{
				Val: 1,
				Left: &tasks.TreeNode222{
					Val:   2,
					Left:  &tasks.TreeNode222{Val: 4},
					Right: &tasks.TreeNode222{Val: 5},
				},
				Right: &tasks.TreeNode222{
					Val:   3,
					Left:  &tasks.TreeNode222{Val: 6},
					Right: &tasks.TreeNode222{Val: 7},
				},
			},
			want: 7,
		},
		{
			name: "incomplete last level - 4 nodes",
			root: &tasks.TreeNode222{
				Val: 1,
				Left: &tasks.TreeNode222{
					Val:  2,
					Left: &tasks.TreeNode222{Val: 4},
				},
				Right: &tasks.TreeNode222{Val: 3},
			},
			want: 4,
		},
		{
			name: "incomplete last level - 5 nodes",
			root: &tasks.TreeNode222{
				Val: 1,
				Left: &tasks.TreeNode222{
					Val:   2,
					Left:  &tasks.TreeNode222{Val: 4},
					Right: &tasks.TreeNode222{Val: 5},
				},
				Right: &tasks.TreeNode222{Val: 3},
			},
			want: 5,
		},
		{
			name: "incomplete last level - 6 nodes",
			root: &tasks.TreeNode222{
				Val: 1,
				Left: &tasks.TreeNode222{
					Val:   2,
					Left:  &tasks.TreeNode222{Val: 4},
					Right: &tasks.TreeNode222{Val: 5},
				},
				Right: &tasks.TreeNode222{
					Val:  3,
					Left: &tasks.TreeNode222{Val: 6},
				},
			},
			want: 6,
		},
		{
			name: "complete tree with 10 nodes",
			root: &tasks.TreeNode222{
				Val: 1,
				Left: &tasks.TreeNode222{
					Val: 2,
					Left: &tasks.TreeNode222{
						Val:   4,
						Left:  &tasks.TreeNode222{Val: 8},
						Right: &tasks.TreeNode222{Val: 9},
					},
					Right: &tasks.TreeNode222{Val: 5},
				},
				Right: &tasks.TreeNode222{
					Val:   3,
					Left:  &tasks.TreeNode222{Val: 6},
					Right: &tasks.TreeNode222{Val: 7},
				},
			},
			want: 9,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.CountNodes222(tt.root)

			if got != tt.want {
				t.Errorf("CountNodes222() = %d, want %d", got, tt.want)
			}
		})
	}
}
