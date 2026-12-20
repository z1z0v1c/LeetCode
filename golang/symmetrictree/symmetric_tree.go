/**
 * 101 - Easy
 *
 * Given the root of a binary tree, determine whether it is symmetric around
 * its center.
 *
 * Example 1:
 *
 *	Input: root = [1,2,2,3,4,4,3]
 *	Output: true
 *
 * Example 2:
 *
 *	Input: root = [1,2,2,null,3,null,3]
 *	Output: false
 *
 * Constraints:
 *
 *	- The number of nodes is in the range [1, 1000].
 *	- -100 <= Node.val <= 100
 *
 * Follow up: Could you solve it both recursively and iteratively?
 */
package symmetrictree

import cs "github.com/z1z0v1c/leetcode/commonstructs"

func isSymmetric(root *cs.TreeNode) bool {
	return isEquals(root.Left, root.Right)
}

func isEquals(node1, node2 *cs.TreeNode) bool {
	if node1 == nil && node2 == nil {
		return true
	}

	if node1 == nil || node2 == nil {
		return false
	}

	if node1.Val != node2.Val {
		return false
	}

	equals := isEquals(node1.Left, node2.Right)
	if !equals {
		return false
	}

	return isEquals(node1.Right, node2.Left)
}
