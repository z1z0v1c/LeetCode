/**
 * 682 - Easy
 *
 * Apply the operations in operations to a record of baseball scores and return
 * the sum of the scores remaining on the record.
 *
 * Operations:
 *   - An integer records that score.
 *   - "D" records double the previous score.
 *   - "+" records the sum of the previous two scores.
 *   - "C" removes the previous score.
 *
 * Example 1:
 *
 *	Input: ops = ["5","2","C","D","+"]
 *	Output: 30
 *	Explanation: The record evolves as [5], [5,2], [5], [5,10], [5,10,15].
 *
 * Example 2:
 *
 *	Input: ops = ["5","-2","4","C","D","9","+","+"]
 *	Output: 27
 *	Explanation: The record evolves as [5], [5,-2], [5,-2,4], [5,-2],
 *	[5,-2,-4], [5,-2,-4,9], [5,-2,-4,9,5], [5,-2,-4,9,5,14].
 *
 * Example 3:
 *
 *	Input: ops = ["1","C"]
 *	Output: 0
 *	Explanation: The score is removed, leaving an empty record.
 *
 * Constraints:
 *
 *	- 1 <= operations.length <= 1000
 *	- Each operation is "C", "D", "+", or an integer in [-3 * 10^4, 3 * 10^4].
 *	- Operations are valid and intermediate sums fit in a 32-bit integer.
 */
package baseballgame

import "strconv"

func calPoints(operations []string) int {
	scores := make([]int16, 0)

	for _, o := range operations {
		switch o {
		case "D":
			l := len(scores)
			scores = append(scores, scores[l-1]*2)
		case "+":
			l := len(scores)
			scores = append(scores, scores[l-2]+scores[l-1])
		case "C":
			l := len(scores)
			scores = scores[:l-1]
		default:
			i, _ := strconv.ParseInt(o, 10, 16)
			scores = append(scores, int16(i))
		}
	}

	var sum int16
	for _, s := range scores {
		sum += s
	}

	return int(sum)
}
