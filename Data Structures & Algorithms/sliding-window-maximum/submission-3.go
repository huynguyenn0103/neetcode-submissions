type HeapItem struct{
	idx int
	val int
}

type MaxHeap []HeapItem
func (h MaxHeap) Len()int {return len(h)}
func (h MaxHeap) Less(i, j int)bool {return h[i].val > h[j].val}
func (h MaxHeap) Swap(i, j int){h[i],h[j] = h[j],h[i]}
func (h *MaxHeap) Push(x interface{}) {*h = append(*h, x.(HeapItem))}
func (h *MaxHeap) Pop() interface{}{
	n := len(*h)
	item := (*h)[n-1]
	*h = (*h)[:n-1]
	return item
}

func maxSlidingWindow(nums []int, k int) []int {
    maxHeap := &MaxHeap{}
	heap.Init(maxHeap)

	result := make([]int, 0)
	n := len(nums)

	for i := 0; i < k-1; i++{
		heap.Push(maxHeap, HeapItem{idx: i, val: nums[i]})
	}

	for right := k-1; right < n; right++{
		heap.Push(maxHeap, HeapItem{idx: right, val: nums[right]})
		for {
			top := (*maxHeap)[0]
			if top.idx >= right - k + 1 && top.idx <= right{
				break
			}
			heap.Pop(maxHeap)
		}
		result = append(result, (*maxHeap)[0].val)
	}
	return result
}
