/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseIfHasK(start *ListNode, k int) (*ListNode, *ListNode){
	count := 0
	for cur := start; cur != nil && count < k; cur = cur.Next{
		count++
	}
	if count != k {
		return start, nil
	}

	var prev *ListNode
	cur := start
	count = 0
	for count < k{
		tmp := cur.Next
		cur.Next = prev
		prev = cur
		cur = tmp
		count++
	}
	start.Next = cur
	return prev, start
}

func reverseKGroup(head *ListNode, k int) *ListNode {
    var result *ListNode
	cur := &ListNode{Next: head}

	for cur != nil{
		start, end := reverseIfHasK(cur.Next, k)
		if result == nil {
			result = start
		}
		cur.Next = start
		cur = end
	}
	return result
}
