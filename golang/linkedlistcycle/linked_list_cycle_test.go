package linkedlistcycle

import (
	"testing"

	cs "github.com/z1z0v1c/leetcode/commonstructs"
)

func TestHasCycle(t *testing.T) {
	tests := []struct {
		name   string
		values []int
		pos    int
		want   bool
	}{
		{
			name:   "cycle connects to index one",
			values: []int{3, 2, 0, -4},
			pos:    1,
			want:   true,
		},
		{
			name:   "cycle connects to head",
			values: []int{1, 2},
			pos:    0,
			want:   true,
		},
		{
			name:   "no cycle",
			values: []int{1},
			pos:    -1,
			want:   false,
		},
		{
			name:   "no cycle with two nodes",
			values: []int{1, 2},
			pos:    -1,
			want:   false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			head := listWithCycle(test.values, test.pos)
			if got := hasCycle(head); got != test.want {
				t.Errorf("hasCycle(head) = %t; want %t", got, test.want)
			}
		})
	}
}

func listWithCycle(values []int, pos int) *cs.ListNode {
	if len(values) == 0 {
		return nil
	}

	nodes := make([]*cs.ListNode, len(values))
	for i, value := range values {
		nodes[i] = &cs.ListNode{Val: value}
		if i > 0 {
			nodes[i-1].Next = nodes[i]
		}
	}
	if pos >= 0 {
		nodes[len(nodes)-1].Next = nodes[pos]
	}

	return nodes[0]
}
