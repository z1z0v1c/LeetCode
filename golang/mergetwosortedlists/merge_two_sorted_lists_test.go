package mergetwosortedlists

import (
	"testing"

	cs "github.com/z1z0v1c/leetcode/commonstructs"
)

func TestMergeTwoLists(t *testing.T) {
	tests := []struct {
		name  string
		list1 []int
		list2 []int
		want  []int
	}{
		{
			name:  "merge sorted lists",
			list1: []int{1, 2, 4},
			list2: []int{1, 3, 4},
			want:  []int{1, 1, 2, 3, 4, 4},
		},
		{
			name:  "both lists empty",
			list1: []int{},
			list2: []int{},
			want:  []int{},
		},
		{
			name:  "one list empty",
			list1: []int{},
			list2: []int{0},
			want:  []int{0},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := mergeTwoLists(listFromValues(test.list1), listFromValues(test.list2))
			want := listFromValues(test.want)
			if !want.Equals(got) {
				t.Errorf("mergeTwoLists(%v, %v) did not return expected list %v", test.list1, test.list2, test.want)
			}
		})
	}
}

func listFromValues(values []int) *cs.ListNode {
	dummy := &cs.ListNode{}
	current := dummy
	for _, value := range values {
		current.Next = &cs.ListNode{Val: value}
		current = current.Next
	}
	return dummy.Next
}
