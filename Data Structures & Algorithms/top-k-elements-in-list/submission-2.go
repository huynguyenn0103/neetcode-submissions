type HeapItem struct {
	freq int
	num int
}
type MaxHeap []HeapItem
func (h MaxHeap) Len()int {return len(h)}
func (h MaxHeap) Less(i, j int)bool {return h[i].freq > h[j].freq}
func (h MaxHeap) Swap(i, j int) {h[i],h[j] = h[j],h[i]}
func (h *MaxHeap) Push(x interface{}) {*h = append(*h, x.(HeapItem))}
func (h *MaxHeap) Pop()interface{}{
	n := len(*h)
	item := (*h)[n-1]
	*h = (*h)[:n-1]
	return item
}

func topKFrequent(nums []int, k int) []int {
	freqByNum := make(map[int]int)
	for _, num := range nums{
		freqByNum[num]++
	}
	maxHeap := &MaxHeap{}
	heap.Init(maxHeap)
	for num, freq := range freqByNum{
		heap.Push(maxHeap, HeapItem{freq, num})
	}
	result := make([]int, 0)
	for k > 0 {
		topItem := heap.Pop(maxHeap).(HeapItem)
		result = append(result, topItem.num)
		k--
	}
	return result
}
