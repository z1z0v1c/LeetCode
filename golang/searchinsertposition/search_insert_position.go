/**
 * 35 - Easy
 *
 * Given a sorted array of distinct integers and a target, return the target's
 * index if found, or the index where it should be inserted to maintain order.
 * The algorithm must run in O(log n) time.
 *
 * Example 1:
 *
 *	Input: nums = [1,3,5,6], target = 5
 *	Output: 2
 *
 * Example 2:
 *
 *	Input: nums = [1,3,5,6], target = 2
 *	Output: 1
 *
 * Example 3:
 *
 *	Input: nums = [1,3,5,6], target = 7
 *	Output: 4
 *
 * Constraints:
 *
 *	- 1 <= nums.length <= 10^4
 *	- -10^4 <= nums[i] <= 10^4
 *	- nums contains distinct values sorted in ascending order.
 *	- -10^4 <= target <= 10^4
 */
package searchinsertposition

func searchInsert(nums []int, target int) int {
	left, right := 0, len(nums)-1

	if nums[left] > target {
		return 0
	}
	if nums[right] < target {
		return len(nums)
	}

	for left <= right {
		middle := (left + right) / 2
		if nums[middle] == target {
			return middle
		} else if nums[middle] < target {
			left = middle + 1
		} else {
			right = middle - 1
		}
	}

	return left
}
