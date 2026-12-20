/**
 * 100 - Easy
 *
 * Given the roots of two binary trees, determine whether they are structurally
 * identical and have the same values at every node.
 *
 * Example 1:
 *
 *	Input: p = [1,2,3], q = [1,2,3]
 *	Output: true
 *
 * Example 2:
 *
 *	Input: p = [1,2], q = [1,null,2]
 *	Output: false
 *
 * Example 3:
 *
 *	Input: p = [1,2,1], q = [1,1,2]
 *	Output: false
 *
 * Constraints:
 *
 *	- The number of nodes in both trees is in the range [0, 100].
 *	- -10^4 <= Node.val <= 10^4
 */
package sametree

import cs "github.com/z1z0v1c/leetcode/commonstructs"

func isSameTree(p *cs.TreeNode, q *cs.TreeNode) bool {
	if p == nil && q == nil {
		return true
	}

	if p == nil || q == nil {
		return false
	} 
	
	if p.Val != q.Val {
		return false
	}
	
	return isSameTree(p.Left, q.Left) && isSameTree(p.Right, q.Right)
}
