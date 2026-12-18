/**
 * 392 - Easy
 *
 * Given two strings s and t, return true if s is a subsequence of t, or false otherwise.
 * A subsequence is formed by deleting zero or more characters without changing the order
 * of the remaining characters.
 *
 * Example 1:
 *
 *	Input: s = "abc", t = "ahbgdc"
 *	Output: true
 *
 * Example 2:
 *
 *	Input: s = "axc", t = "ahbgdc"
 *	Output: false
 *
 * Constraints:
 *
 *	- 0 <= s.length <= 100
 *	- 0 <= t.length <= 10^4
 *	- s and t consist only of lowercase English letters.
 *
 * Follow up: How would you change your code if there were many incoming strings s
 * to check against the same t?
 */
package issubsequence

func isSubsequence(s string, t string) bool {
	if len(s) == 0 {
		return true
	}
	if len(t) == 0 {
		return false
	}

	index := 0
	for i := 0; i < len(s); i++ {
		found := false
		for j := index; j < len(t); j++ {
			if s[i] == t[j] {
				found = true
				index = j + 1
				break
			}
		}

		if !found {
			return false
		}
	}

	return true
}
