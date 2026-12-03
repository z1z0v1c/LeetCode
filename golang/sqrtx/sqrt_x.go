/**
 * 69 - Easy
 *
 * Given a non-negative integer x, return its square root rounded down to
 * the nearest integer. Do not use a built-in exponent function or operator.
 *
 * Example 1:
 *
 *	Input: x = 4
 *	Output: 2
 *	Explanation: The square root of 4 is 2.
 *
 * Example 2:
 *
 *	Input: x = 8
 *	Output: 2
 *	Explanation: The square root of 8 is approximately 2.82842, rounded down to 2.
 *
 * Constraints:
 *
 *	- 0 <= x <= 2^31 - 1
 */
package sqrtx

func mySqrt(x int) int {
	left, right := 0, x

	for left <= right {
		middle := (left + right) / 2

		if middle*middle == x {
			return middle
		} else if middle*middle < x {
			left = middle + 1
		} else {
			right = middle - 1
		}
	}

	return left - 1
}
