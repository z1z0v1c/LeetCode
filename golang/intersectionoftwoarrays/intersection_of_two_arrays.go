/**
 * 349 - Easy
 *
 * Given two integer arrays nums1 and nums2, return an array of their intersection.
 * Each element in the result must be unique, and the result may be in any order.
 *
 * Example 1:
 *
 *	Input: nums1 = [1,2,2,1], nums2 = [2,2]
 *	Output: [2]
 *
 * Example 2:
 *
 *	Input: nums1 = [4,9,5], nums2 = [9,4,9,8,4]
 *	Output: [9,4]
 *
 * Constraints:
 *
 *	- 1 <= nums1.length, nums2.length <= 1000
 *	- 0 <= nums1[i], nums2[i] <= 1000
 */
package intersectionoftwoarrays

func intersection(nums1 []int, nums2 []int) []int {
	var shorter []int
	var longer []int
	var m map[int]int
	var set map[int]int

	if len(nums1) < len(nums2) {
		shorter = nums1
		longer = nums2
		m = make(map[int]int, len(nums1))
		set = make(map[int]int, len(nums1))
	} else {
		shorter = nums2
		longer = nums1
		m = make(map[int]int, len(nums2))
		set = make(map[int]int, len(nums2))
	}

	for i := 0; i < len(shorter); i++ {
		m[shorter[i]]++
	}

	for i := 0; i < len(longer); i++ {
		if _, ok := m[longer[i]]; ok {
			set[longer[i]] = i
		}
	}
	
	keys := make([]int, 0)
	for k, _ := range set {
		keys = append(keys, k)
	}

	return keys
}
