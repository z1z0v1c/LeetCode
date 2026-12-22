/**
 * 1046 - Easy
 *
 * Repeatedly smash the two heaviest stones together. Equal stones are both
 * destroyed; otherwise, the lighter stone is destroyed and the heavier stone
 * is replaced by their difference. Return the last stone's weight, or 0 if
 * no stones remain.
 *
 * Example 1:
 *
 *	Input: stones = [2,7,4,1,8,1]
 *	Output: 1
 *	Explanation: Smashing 7 and 8 leaves 1; continuing this process leaves one
 *	stone of weight 1.
 *
 * Example 2:
 *
 *	Input: stones = [1]
 *	Output: 1
 *
 * Constraints:
 *
 *	- 1 <= stones.length <= 30
 *	- 1 <= stones[i] <= 1000
 */
package laststoneweight

import "container/heap"

type Heap []int

func (h Heap) Len() int { return len(h) }
func (h Heap) Less(i, j int) bool { return h[i] > h[j] }
func (h Heap) Swap(i, j int) { h[i], h[j] = h[j], h[i] }

func (h *Heap) Push(val any) {
	*h = append(*h, val.(int))
}

func (h *Heap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	*h = old[0 : n-1]
	return x
}

func lastStoneWeight(stones []int) int {
	h := Heap(stones)
	heap.Init(&h)

	for h.Len() > 1 {
		x := heap.Pop(&h).(int)
		y := heap.Pop(&h).(int)
		if x != y {
			heap.Push(&h, x-y)
		}
	}

	if h.Len() == 1 {
		return heap.Pop(&h).(int)
	}
	
	return 0
}
