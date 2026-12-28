/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func removeNthFromEnd(head *ListNode, n int) *ListNode {
    size := 0
	for cur := head; cur != nil; cur = cur.Next {
		size++
	}

	removeIdx := size - n

	if removeIdx == 0{
		cur := head
		head = head.Next
		cur.Next = nil
	} else {
		cur := head
		for idx := 0 ; idx < removeIdx - 1; idx++{
			cur = cur.Next
		}
		tmp := cur.Next
		cur.Next = cur.Next.Next
		tmp.Next = nil
	}
	return head
}
