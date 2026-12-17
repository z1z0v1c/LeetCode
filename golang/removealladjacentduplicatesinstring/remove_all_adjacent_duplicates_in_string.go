/**
 * 1047 - Easy
 *
 * Given a string s of lowercase English letters, repeatedly remove adjacent
 * pairs of equal letters until no such pair remains. Return the final string.
 *
 * Example 1:
 *
 *	Input: s = "abbaca"
 *	Output: "ca"
 *	Explanation: Remove "bb" to get "aaca", then remove "aa" to get "ca".
 *
 * Example 2:
 *
 *	Input: s = "azxxzy"
 *	Output: "ay"
 *
 * Constraints:
 *
 *	- 1 <= s.length <= 10^5
 *	- s consists of lowercase English letters.
 */
package removealladjacentduplicatesinstring

func removeDuplicates(s string) string {
	stack := []byte{}

	for i := 0; i < len(s); i++ {
		if len(stack) > 0 && stack[len(stack)-1] == s[i] {
			stack = stack[:len(stack)-1]
			continue
		}

		stack = append(stack, s[i])
	}

	return string(stack)
}
