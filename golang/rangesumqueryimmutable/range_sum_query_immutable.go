/**
 * 303 - Easy
 *
 * Implement NumArray to handle queries that return the sum of nums between
 * indices left and right, inclusive.
 *
 * Example 1:
 *
 *	Input
 *	["NumArray", "sumRange", "sumRange", "sumRange"]
 *	[[[-2, 0, 3, -5, 2, -1]], [0, 2], [2, 5], [0, 5]]
 *
 *	Output
 *	[null, 1, -1, -3]
 *
 *	Explanation
 *	numArray := Constructor([]int{-2, 0, 3, -5, 2, -1})
 *	numArray.SumRange(0, 2) // returns 1
 *	numArray.SumRange(2, 5) // returns -1
 *	numArray.SumRange(0, 5) // returns -3
 *
 * Constraints:
 *
 *	- 1 <= nums.length <= 10^4
 *	- -10^5 <= nums[i] <= 10^5
 *	- 0 <= left <= right < nums.length
 *	- At most 10^4 calls will be made to SumRange.
 */
package rangesumqueryimmutable

type NumArray struct {
	nums []int
}

func Constructor(nums []int) NumArray {
	sums := make([]int, len(nums)+1)

	for i := 0; i < len(nums); i++ {
		sums[i+1] = sums[i] + nums[i]
	}

	return NumArray{
		nums: sums,
	}
}

func (numArray *NumArray) SumRange(left int, right int) int {
	return numArray.nums[right+1] - numArray.nums[left]
}
