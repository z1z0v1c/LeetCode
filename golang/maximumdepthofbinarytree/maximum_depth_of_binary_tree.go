/**
 * 104 - Easy
 *
 * Given the root of a binary tree, return its maximum depth: the number of nodes
 * along the longest path from the root to a leaf.
 *
 * Example 1:
 *
 *	Input: root = [3,9,20,null,null,15,7]
 *	Output: 3
 *
 * Example 2:
 *
 *	Input: root = [1,null,2]
 *	Output: 2
 *
 * Constraints:
 *
 *	- The number of nodes in the tree is in the range [0, 10^4].
 *	- -100 <= Node.val <= 100
 */
package maximumdepthofbinarytree

import cs "github.com/z1z0v1c/leetcode/commonstructs"

func maxDepth(root *cs.TreeNode) int {
	return depth(root, 0)
}

func depth(root *cs.TreeNode, count int) int {
	if root == nil {
		return count
	}

	count++

	return max(depth(root.Left, count), depth(root.Right, count))
}

