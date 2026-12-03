package maximumaveragei

import (
	"math"
	"testing"
)

func TestFindMaxAverage(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		k    int
		want float64
	}{
		{
			name: "maximum average subarray",
			nums: []int{1, 12, -5, -6, 50, 3},
			k:    4,
			want: 12.75,
		},
		{
			name: "single element",
			nums: []int{5},
			k:    1,
			want: 5,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := findMaxAverage(test.nums, test.k)
			if math.Abs(got-test.want) >= 1e-5 {
				t.Errorf("findMaxAverage(%v, %d) = %f; want %f", test.nums, test.k, got, test.want)
			}
		})
	}
}
