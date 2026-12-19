/**
 * 21 - Easy
 *
 * Merge two sorted linked lists into one sorted list by rearranging their
 * existing links, and return the head of the merged list.
 *
 * Example 1:
 *
 *	Input: list1 = [1,2,4], list2 = [1,3,4]
 *	Output: [1,1,2,3,4,4]
 *
 * Example 2:
 *
 *	Input: list1 = [], list2 = []
 *	Output: []
 *
 * Example 3:
 *
 *	Input: list1 = [], list2 = [0]
 *	Output: [0]
 *
 * Constraints:
 *
 *	- The number of nodes in both lists is in the range [0, 50].
 *	- -100 <= Node.val <= 100
 *	- Both lists are sorted in non-decreasing order.
 */
package mergetwosortedlists

import cs "github.com/z1z0v1c/leetcode/commonstructs"

func mergeTwoLists(list1 *cs.ListNode, list2 *cs.ListNode) *cs.ListNode {
	if list1 == nil {
		return list2
	}
	if list2 == nil {
		return list1
	}

	var head *cs.ListNode
	if list1.Val < list2.Val {
		head = list1
		list1 = list1.Next
	} else {
		head = list2
		list2 = list2.Next
	}

	var mergedList = head
	for {
		if list1 == nil {
			head.Next = list2
			break
		}
		if list2 == nil {
			head.Next = list1
			break
		}

		if list1.Val < list2.Val {
			head.Next = list1
			list1 = list1.Next
		} else {
			head.Next = list2
			list2 = list2.Next
		}

		head = head.Next
	}

	return mergedList
}
