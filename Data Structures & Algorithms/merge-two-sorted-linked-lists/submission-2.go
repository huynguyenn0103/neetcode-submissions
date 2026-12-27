/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func mergeTwoLists(list1 *ListNode, list2 *ListNode) *ListNode {
    cur1, cur2 := list1, list2
	var result, cur *ListNode
	for cur1 != nil || cur2 != nil {
		var val int
		if cur2 == nil || (cur1 != nil && cur1.Val <= cur2.Val) {
			val = cur1.Val
			cur1 = cur1.Next
		} else {
			val = cur2.Val
			cur2 = cur2.Next
		}
		newNode := &ListNode{Val: val}
		if result == nil {
			result = newNode
			cur = newNode
		} else {
			cur.Next = newNode
			cur = cur.Next
		}
	}
	return result
}
