/**
 * 1480 - Easy
 *
 * Given an integer array nums, return its running sum, where runningSum[i]
 * is the sum of nums[0] through nums[i].
 *
 * Example 1:
 *
 *	Input: nums = [1,2,3,4]
 *	Output: [1,3,6,10]
 *	Explanation: [1, 1+2, 1+2+3, 1+2+3+4]
 *
 * Example 2:
 *
 *	Input: nums = [1,1,1,1,1]
 *	Output: [1,2,3,4,5]
 *	Explanation: [1, 1+1, 1+1+1, 1+1+1+1, 1+1+1+1+1]
 *
 * Example 3:
 *
 *	Input: nums = [3,1,2,10,1]
 *	Output: [3,4,6,16,17]
 *
 * Constraints:
 *
 *	- 1 <= nums.length <= 1000
 *	- -10^6 <= nums[i] <= 10^6
 */
package runningsumof1darray

func runningSum(nums []int) []int {
	for i := 1; i < len(nums); i++ {
		nums[i] += nums[i-1]
	}
	return nums
}
