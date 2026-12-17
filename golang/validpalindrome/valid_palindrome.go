/**
 * 125 - Easy
 *
 * Given a string s, return true if it is a palindrome after converting uppercase
 * letters to lowercase and removing non-alphanumeric characters.
 *
 * Example 1:
 *
 *	Input: s = "A man, a plan, a canal: Panama"
 *	Output: true
 *
 * Example 2:
 *
 *	Input: s = "race a car"
 *	Output: false
 *
 * Example 3:
 *
 *	Input: s = " "
 *	Output: true
 *
 * Constraints:
 *
 *	- 1 <= s.length <= 2 * 10^5
 *	- s consists only of printable ASCII characters.
 */
package validpalindrome

import (
	"strings"
)

func isPalindrome(s string) bool {
	runes := make([]rune, 0)

	s = strings.ToLower(s)
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			runes = append(runes, r)
		}
	}

	l := len(runes)

	for i := 0; i < l/2; i++ {
		if runes[i] != runes[l-i-1] {
			return false
		}
	}

	return true
}
