/**
 * 141 - Easy
 *
 * Given the head of a linked list, determine whether following the next
 * pointers eventually reaches a node again.
 *
 * Example 1:
 *
 *	Input: head = [3,2,0,-4], pos = 1
 *	Output: true
 *	Explanation: The tail connects to the node at index 1.
 *
 * Example 2:
 *
 *	Input: head = [1,2], pos = 0
 *	Output: true
 *	Explanation: The tail connects to the node at index 0.
 *
 * Example 3:
 *
 *	Input: head = [1], pos = -1
 *	Output: false
 *	Explanation: There is no cycle.
 *
 * Constraints:
 *
 *	- The number of nodes is in the range [0, 10^4].
 *	- -10^5 <= Node.val <= 10^5
 *	- pos is -1 or a valid index in the linked list.
 *
 * Follow up: Can you solve it using O(1) memory?
 */
package linkedlistcycle

import cs "github.com/z1z0v1c/leetcode/commonstructs"

func hasCycle(head *cs.ListNode) bool {
	if head == nil || head.Next == nil {
		return false
	}

	slow := head.Next
	fast := head.Next.Next
	for slow != nil && fast != nil {
		if slow == fast {
			return true
		}

		if fast.Next == nil {
			return false
		}

		slow = slow.Next
		fast = fast.Next.Next
	}

	return false
}
