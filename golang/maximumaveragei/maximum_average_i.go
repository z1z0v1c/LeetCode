/**
 * 643 - Easy
 *
 * Given an integer array nums and an integer k, return the maximum average value
 * of a contiguous subarray of nums with length k.
 *
 * Example 1:
 *
 *	Input: nums = [1,12,-5,-6,50,3], k = 4
 *	Output: 12.75000
 *	Explanation: (12 - 5 - 6 + 50) / 4 = 51 / 4 = 12.75
 *
 * Example 2:
 *
 *	Input: nums = [5], k = 1
 *	Output: 5.00000
 *
 * Constraints:
 *
 *	- n == nums.length
 *	- 1 <= k <= n <= 10^5
 *	- -10^4 <= nums[i] <= 10^4
 */
package maximumaveragei

func findMaxAverage(nums []int, k int) float64 {
	var max, sum int
	for i := 0; i < k; i++ {
		sum += nums[i]
	}
	max = sum
	
	for i := k; i < len(nums); i++ {
		sum = sum - nums[i-k] + nums[i]
		if sum > max {
			max = sum
		}
	}

	return float64(max) / float64(k)
}
