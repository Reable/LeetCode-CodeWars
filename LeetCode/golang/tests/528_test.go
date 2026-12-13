package tests

import (
	"golang/tasks"
	"testing"
)

func TestConstructor528(t *testing.T) {
	tests := []struct {
		name    string
		weights []int
		want    []int
		total   int
	}{
		{
			name:    "basic",
			weights: []int{1, 3, 2},
			want:    []int{1, 4, 6},
			total:   6,
		},
		{
			name:    "single element",
			weights: []int{5},
			want:    []int{5},
			total:   5,
		},
		{
			name:    "equal weights",
			weights: []int{2, 2, 2},
			want:    []int{2, 4, 6},
			total:   6,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tasks.Constructor528(tt.weights)

			if got.Total != tt.total {
				t.Errorf("total = %d, want %d", got.Total, tt.total)
			}

			if len(got.Prefix) != len(tt.want) {
				t.Fatalf("prefix length = %d, want %d", len(got.Prefix), len(tt.want))
			}

			for i := range tt.want {
				if got.Prefix[i] != tt.want[i] {
					t.Errorf("prefix[%d] = %d, want %d", i, got.Prefix[i], tt.want[i])
				}
			}
		})
	}
}

func TestPickIndex528(t *testing.T) {
	s := tasks.Constructor528([]int{1, 3, 2})

	for i := 0; i < 10000; i++ {
		got := s.PickIndex528()

		if got < 0 || got >= 3 {
			t.Fatalf("invalid index: %d", got)
		}
	}
}

func TestPickIndex528Distribution(t *testing.T) {
	s := tasks.Constructor528([]int{1, 3, 2})

	const iterations = 100000

	counts := make([]int, 3)

	for i := 0; i < iterations; i++ {
		index := s.PickIndex528()
		counts[index]++
	}

	expected := []float64{
		0.1667,
		0.5000,
		0.3333,
	}

	for i, count := range counts {
		actual := float64(count) / iterations

		if diff := actual - expected[i]; diff > 0.02 || diff < -0.02 {
			t.Errorf(
				"index %d: probability = %.4f, expected approximately %.4f",
				i, actual, expected[i],
			)
		}
	}
}
