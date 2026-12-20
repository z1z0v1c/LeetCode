package maximumdepthofbinarytree

import (
	"testing"

	cs "github.com/z1z0v1c/leetcode/commonstructs"
)

func TestMaxDepth(t *testing.T) {
	tests := []struct {
		name string
		root *cs.TreeNode
		want int
	}{
		{
			name: "balanced branches",
			root: &cs.TreeNode{
				Val: 3,
				Left: &cs.TreeNode{
					Val: 9,
				},
				Right: &cs.TreeNode{
					Val:   20,
					Left:  &cs.TreeNode{Val: 15},
					Right: &cs.TreeNode{Val: 7},
				},
			},
			want: 3,
		},
		{
			name: "right child",
			root: &cs.TreeNode{
				Val:   1,
				Right: &cs.TreeNode{Val: 2},
			},
			want: 2,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := maxDepth(test.root); got != test.want {
				t.Errorf("maxDepth(root) = %d; want %d", got, test.want)
			}
		})
	}
}
