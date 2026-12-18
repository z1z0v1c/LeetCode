package movezeroes

import "testing"

func TestMoveZeroes(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{
			name: "move multiple zeroes",
			nums: []int{0, 1, 0, 3, 12},
			want: []int{1, 3, 12, 0, 0},
		},
		{
			name: "single zero",
			nums: []int{0},
			want: []int{0},
		},
		{
			name: "leading non-zero",
			nums: []int{1, 0, 1},
			want: []int{1, 1, 0},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			nums := append([]int(nil), test.nums...)
			moveZeroes(nums)

			if len(nums) != len(test.want) {
				t.Fatalf("moveZeroes(%v) produced %v; want %v", test.nums, nums, test.want)
			}
			for i := range nums {
				if nums[i] != test.want[i] {
					t.Errorf("moveZeroes(%v) produced %v; want %v", test.nums, nums, test.want)
					return
				}
			}
		})
	}
}
