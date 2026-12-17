/**
 * 350 - Easy
 *
 * Given two integer arrays nums1 and nums2, return an array of their intersection.
 * Each element must appear as many times as it shows in both arrays, and the result
 * may be in any order.
 *
 * Example 1:
 *
 *	Input: nums1 = [1,2,2,1], nums2 = [2,2]
 *	Output: [2,2]
 *
 * Example 2:
 *
 *	Input: nums1 = [4,9,5], nums2 = [9,4,9,8,4]
 *	Output: [4,9]
 *
 * Constraints:
 *
 *	- 1 <= nums1.length, nums2.length <= 1000
 *	- 0 <= nums1[i], nums2[i] <= 1000
 */
package intersectionoftwoarraysii

func intersect(nums1 []int, nums2 []int) []int {
	temp := make(map[int][]int)
	for _, n := range nums1 {
		if _, ok := temp[n]; !ok {
			temp[n] = []int{0, 0}
		}
		temp[n][0]++
	}

	res := []int{}
	for _, n := range nums2 {
		if _, ok := temp[n]; ok && temp[n][1] < temp[n][0] {
			res = append(res, n)
			temp[n][1]++
		}
	}

	return res
}
