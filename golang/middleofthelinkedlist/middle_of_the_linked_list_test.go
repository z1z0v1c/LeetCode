package middleofthelinkedlist

import (
	"testing"

	cs "github.com/z1z0v1c/leetcode/commonstructs"
)

func TestMiddleNode(t *testing.T) {
	tests := []struct {
		name string
		head []int
		want []int
	}{
		{
			name: "odd number of nodes",
			head: []int{1, 2, 3, 4, 5},
			want: []int{3, 4, 5},
		},
		{
			name: "even number of nodes returns second middle",
			head: []int{1, 2, 3, 4, 5, 6},
			want: []int{4, 5, 6},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := middleNode(listFromValues(test.head))
			want := listFromValues(test.want)
			if !want.Equals(got) {
				t.Errorf("middleNode(%v) did not return expected list %v", test.head, test.want)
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
