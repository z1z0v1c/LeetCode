/**
 * 283 - Easy
 *
 * Given an integer array nums, move all zeroes to the end while maintaining
 * the relative order of the non-zero elements. Modify nums in-place.
 *
 * Example 1:
 *
 *	Input: nums = [0,1,0,3,12]
 *	Output: [1,3,12,0,0]
 *
 * Example 2:
 *
 *	Input: nums = [0]
 *	Output: [0]
 *
 * Constraints:
 *
 *	- 1 <= nums.length <= 10^4
 *	- -2^31 <= nums[i] <= 2^31 - 1
 *
 * Follow up: Could you minimize the total number of operations done?
 */
package movezeroes

func moveZeroes(nums []int) {
	for i := 0; i < len(nums); i++ {
		if nums[i] == 0 {
			for j := i + 1; j < len(nums); j++ {
				if nums[j] != 0 {
					nums[i] = nums[j]
					nums[j] = 0
					break
				}
			}
		}
	}
}
