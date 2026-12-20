/**
 * 700 - Easy
 *
 * Given the root of a binary search tree and a value, return the subtree rooted
 * at the node with that value, or nil if no such node exists.
 *
 * Example 1:
 *
 *	Input: root = [4,2,7,1,3], val = 2
 *	Output: [2,1,3]
 *
 * Example 2:
 *
 *	Input: root = [4,2,7,1,3], val = 5
 *	Output: []
 *
 * Constraints:
 *
 *	- The number of nodes in the tree is in the range [1, 5000].
 *	- 1 <= Node.val <= 10^7
 *	- root is a binary search tree.
 *	- 1 <= val <= 10^7
 */
package searchinabinarysearchtree

import cs "github.com/z1z0v1c/leetcode/commonstructs"

func searchBST(root *cs.TreeNode, val int) *cs.TreeNode {
	if root == nil || root.Val == val {
		return root
	}
	
	if  val < root.Val {
		return searchBST(root.Left, val)
	} else {
		return searchBST(root.Right, val)
	}
}
