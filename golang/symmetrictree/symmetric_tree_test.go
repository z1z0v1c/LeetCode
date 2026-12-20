package symmetrictree

import (
	"testing"

	cs "github.com/z1z0v1c/leetcode/commonstructs"
)

func TestIsSymmetric(t *testing.T) {
	tests := []struct {
		name string
		root *cs.TreeNode
		want bool
	}{
		{
			name: "symmetric tree",
			root: &cs.TreeNode{
				Val: 1,
				Left: &cs.TreeNode{
					Val:   2,
					Left:  &cs.TreeNode{Val: 3},
					Right: &cs.TreeNode{Val: 4},
				},
				Right: &cs.TreeNode{
					Val:   2,
					Left:  &cs.TreeNode{Val: 4},
					Right: &cs.TreeNode{Val: 3},
				},
			},
			want: true,
		},
		{
			name: "asymmetric tree",
			root: &cs.TreeNode{
				Val: 1,
				Left: &cs.TreeNode{
					Val:   2,
					Right: &cs.TreeNode{Val: 3},
				},
				Right: &cs.TreeNode{
					Val:   2,
					Right: &cs.TreeNode{Val: 3},
				},
			},
			want: false,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isSymmetric(test.root); got != test.want {
				t.Errorf("isSymmetric(root) = %t; want %t", got, test.want)
			}
		})
	}
}
