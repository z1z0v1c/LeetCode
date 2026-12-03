package runningsumof1darray

import "testing"

func TestRunningSum(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		want []int
	}{
		{
			name: "increasing values",
			nums: []int{1, 2, 3, 4},
			want: []int{1, 3, 6, 10},
		},
		{
			name: "identical values",
			nums: []int{1, 1, 1, 1, 1},
			want: []int{1, 2, 3, 4, 5},
		},
		{
			name: "mixed values",
			nums: []int{3, 1, 2, 10, 1},
			want: []int{3, 4, 6, 16, 17},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := runningSum(test.nums)
			if len(got) != len(test.want) {
				t.Fatalf("runningSum(%v) = %v; want %v", test.nums, got, test.want)
			}
			for i := range got {
				if got[i] != test.want[i] {
					t.Errorf("runningSum(%v) = %v; want %v", test.nums, got, test.want)
					return
				}
			}
		})
	}
}
