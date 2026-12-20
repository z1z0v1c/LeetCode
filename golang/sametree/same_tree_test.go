package sametree

import (
	"testing"

	cs "github.com/z1z0v1c/leetcode/commonstructs"
)

func TestIsSameTree(t *testing.T) {
	tests := []struct {
		name string
		p    *cs.TreeNode
		q    *cs.TreeNode
		want bool
	}{
		{
			name: "identical trees",
			p: &cs.TreeNode{
				Val:   1,
				Left:  &cs.TreeNode{Val: 2},
				Right: &cs.TreeNode{Val: 3},
			},
			q: &cs.TreeNode{
				Val:   1,
				Left:  &cs.TreeNode{Val: 2},
				Right: &cs.TreeNode{Val: 3},
			},
			want: true,
		},
		{
			name: "different structure",
			p: &cs.TreeNode{
				Val:  1,
				Left: &cs.TreeNode{Val: 2},
			},
			q: &cs.TreeNode{
				Val:   1,
				Right: &cs.TreeNode{Val: 2},
			},
			want: false,
		},
		{
			name: "different node values",
			p: &cs.TreeNode{
				Val:   1,
				Left:  &cs.TreeNode{Val: 2},
				Right: &cs.TreeNode{Val: 1},
			},
			q: &cs.TreeNode{
				Val:   1,
				Left:  &cs.TreeNode{Val: 1},
				Right: &cs.TreeNode{Val: 2},
			},
			want: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isSameTree(test.p, test.q); got != test.want {
				t.Errorf("isSameTree(p, q) = %t; want %t", got, test.want)
			}
		})
	}
}
