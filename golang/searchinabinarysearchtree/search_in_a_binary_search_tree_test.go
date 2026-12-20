package searchinabinarysearchtree

import (
	"testing"

	cs "github.com/z1z0v1c/leetcode/commonstructs"
)

func TestSearchBST(t *testing.T) {
	tests := []struct {
		name string
		root *cs.TreeNode
		val  int
		want *cs.TreeNode
	}{
		{
			name: "value exists",
			root: &cs.TreeNode{
				Val: 4,
				Left: &cs.TreeNode{
					Val:   2,
					Left:  &cs.TreeNode{Val: 1},
					Right: &cs.TreeNode{Val: 3},
				},
				Right: &cs.TreeNode{Val: 7},
			},
			val: 2,
			want: &cs.TreeNode{
				Val:   2,
				Left:  &cs.TreeNode{Val: 1},
				Right: &cs.TreeNode{Val: 3},
			},
		},
		{
			name: "value does not exist",
			root: &cs.TreeNode{
				Val: 4,
				Left: &cs.TreeNode{
					Val:   2,
					Left:  &cs.TreeNode{Val: 1},
					Right: &cs.TreeNode{Val: 3},
				},
				Right: &cs.TreeNode{Val: 7},
			},
			val:  5,
			want: nil,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := searchBST(test.root, test.val)
			if !test.want.Equals(got) {
				t.Errorf("searchBST(root, %d) did not return the expected subtree", test.val)
			}
		})
	}
}
