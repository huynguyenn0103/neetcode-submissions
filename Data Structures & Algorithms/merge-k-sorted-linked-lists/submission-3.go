/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

type MinHeap []*ListNode
func (h MinHeap) Len()int{return len(h)}
func (h MinHeap) Swap(i, j int){h[i],h[j] = h[j],h[i]}
func (h MinHeap) Less(i, j int)bool {return h[i].Val < h[j].Val}
func (h *MinHeap) Push(x interface{}){*h = append(*h, x.(*ListNode))}
func (h *MinHeap) Pop()interface{}{
	n := len(*h)
	item := (*h)[n-1]
	*h = (*h)[:n-1]
	return item
}

func mergeKLists(lists []*ListNode) *ListNode {
    minHeap := &MinHeap{}
	heap.Init(minHeap)

	for _, node := range lists{
		if node == nil {continue}
		heap.Push(minHeap, node)
	}

	var result, cur *ListNode

	for minHeap.Len() > 0 {
		topNode := heap.Pop(minHeap).(*ListNode)
		if result == nil {
			result = topNode
			cur = topNode
		} else {
			cur.Next = topNode
			cur = cur.Next
		}

		if topNode.Next != nil {
			heap.Push(minHeap, topNode.Next)
		}
	}

	return result
}
