/**
 * 876 - Easy
 *
 * Given the head of a singly linked list, return its middle node. If there are
 * two middle nodes, return the second one.
 *
 * Example 1:
 *
 *	Input: head = [1,2,3,4,5]
 *	Output: [3,4,5]
 *	Explanation: The middle node has value 3.
 *
 * Example 2:
 *
 *	Input: head = [1,2,3,4,5,6]
 *	Output: [4,5,6]
 *	Explanation: Of the two middle nodes, return the one with value 4.
 *
 * Constraints:
 *
 *	- The number of nodes is in the range [1, 100].
 *	- 1 <= Node.val <= 100
 */
package middleofthelinkedlist

import cs "github.com/z1z0v1c/leetcode/commonstructs"

func middleNode(head *cs.ListNode) *cs.ListNode {
	slow, fast := head, head
	for fast != nil && fast.Next != nil {
		slow = slow.Next
		fast = fast.Next.Next
	}

	return slow
}
