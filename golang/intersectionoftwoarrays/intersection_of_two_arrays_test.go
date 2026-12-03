package intersectionoftwoarrays

import "testing"

func TestIntersection(t *testing.T) {
	tests := []struct {
		name  string
		nums1 []int
		nums2 []int
		want  []int
	}{
		{
			name:  "duplicate values",
			nums1: []int{1, 2, 2, 1},
			nums2: []int{2, 2},
			want:  []int{2},
		},
		{
			name:  "result may be in any order",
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
			got := intersection(test.nums1, test.nums2)
			if len(got) != len(test.want) {
				t.Fatalf("intersection(%v, %v) returned %v; want %v", test.nums1, test.nums2, got, test.want)
			}

			wantSet := make(map[int]struct{}, len(test.want))
			for _, num := range test.want {
				wantSet[num] = struct{}{}
			}
			for _, num := range got {
				if _, exists := wantSet[num]; !exists {
					t.Errorf("intersection(%v, %v) returned unexpected value %d", test.nums1, test.nums2, num)
				}
				delete(wantSet, num)
			}
		})
	}
}
