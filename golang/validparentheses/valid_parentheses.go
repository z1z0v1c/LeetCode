/**
 * 20 - Easy
 *
 * Given a string s containing only parentheses, brackets, and braces, determine
 * whether the brackets are closed by the same type and in the correct order.
 *
 * Example 1:
 *
 *	Input: s = "()"
 *	Output: true
 *
 * Example 2:
 *
 *	Input: s = "()[]{}"
 *	Output: true
 *
 * Example 3:
 *
 *	Input: s = "(]"
 *	Output: false
 *
 * Example 4:
 *
 *	Input: s = "([])"
 *	Output: true
 *
 * Example 5:
 *
 *	Input: s = "([)]"
 *	Output: false
 *
 * Constraints:
 *
 *	- 1 <= s.length <= 10^4
 *	- s consists only of parentheses: '()[]{}'.
 */
package validparentheses

func isValid(s string) bool {
	stack := make([]rune, 0, len(s)/2+1)

	for _, r := range s {
		switch r {
		case '(', '[', '{':
			stack = append(stack, r)
		case ')':
			if len(stack) == 0 || stack[len(stack)-1] != '(' {
				return false
			} else {
				stack = stack[:len(stack)-1]
			}
		case ']':
			if len(stack) == 0 || stack[len(stack)-1] != '[' {
				return false
			} else {
				stack = stack[:len(stack)-1]
			}
		case '}':
			if len(stack) == 0 || stack[len(stack)-1] != '{' {
				return false
			} else {
				stack = stack[:len(stack)-1]
			}
		}
	}

	if len(stack) != 0 {
		return false
	}

	return true
}
