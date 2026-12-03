/** 
 * 242 - Easy
 * 
 * Given two strings s and t, return true if t is an anagram of s, and false otherwise.
 * 
 * Example 1:
 * 
 * 	Input: s = "anagram", t = "nagaram"
 * 	Output: true
 * 
 * Example 2:
 * 
 * 	Input: s = "rat", t = "car"
 * 	Output: false
 * 
 * Constraints:
 * 
 * 	- 1 <= s.length, t.length <= 5 * 104
 * 	- s and t consist of lowercase English letters.
 * 
 * Follow up: What if the inputs contain Unicode characters? How would you adapt your solution to such a case?
 */
package validanagram

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sRunes := []rune(s)
	tRunes := []rune(t)

	sRunesCount := make(map[rune]int, len(sRunes))
	tRunesCount := make(map[rune]int, len(t))

	for i := 0; i < len(sRunes); i++ {
		sRunesCount[sRunes[i]]++;
		tRunesCount[tRunes[i]]++;
	}

	// returns zero value for missing keys
	for k, v := range sRunesCount {
		if tRunesCount[k] != v {
			return false
		}
	}

	return true
}

