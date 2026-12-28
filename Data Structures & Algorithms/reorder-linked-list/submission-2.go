/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reorderList(head *ListNode) {
   arr := make([]*ListNode, 0)
   cur := head
   for cur != nil {
	arr = append(arr, cur)
	cur = cur.Next
   } 
   n := len(arr)
   cur = head

   count := 0
   idx := 0

   for count < n-1 {
	if idx < n/2{
		idx = n-1-idx
	} else {
		idx = n-idx
	}
	cur.Next = arr[idx]
	cur = cur.Next
	count++
   }
   cur.Next = nil
}
