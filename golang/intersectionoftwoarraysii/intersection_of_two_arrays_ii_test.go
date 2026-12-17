package intersectionoftwoarraysii

import "testing"

func TestIntersect(t *testing.T) {
	tests := []struct {
		name  string
		nums1 []int
		nums2 []int
		want  []int
	}{
		{
			name:  "intersection keeps shared duplicates",
			nums1: []int{1, 2, 2, 1},
			nums2: []int{2, 2},
			want:  []int{2, 2},
		},
		{
			name:  "intersection uses minimum occurrence counts",
			nums1: []int{4, 9, 5},
			nums2: []int{9, 4, 9, 8, 4},
			want:  []int{4, 9},
		},
		{
			name:  "no common values",
			nums1: []int{1, 3},
			nums2: []int{2, 4},
			want:  []int{},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := intersect(test.nums1, test.nums2)
			if len(got) != len(test.want) {
				t.Fatalf("intersect(%v, %v) returned %v; want %v", test.nums1, test.nums2, got, test.want)
			}

			counts := make(map[int]int, len(test.want))
			for _, num := range test.want {
				counts[num]++
			}
			for _, num := range got {
				if counts[num] == 0 {
					t.Errorf("intersect(%v, %v) returned unexpected value %d", test.nums1, test.nums2, num)
				} else {
					counts[num]--
				}
			}
		})
	}
}
