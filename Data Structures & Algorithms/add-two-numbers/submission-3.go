/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    ptr1, ptr2 := l1, l2
	var prev *ListNode

	carry := 0

	for ptr1 != nil && ptr2 != nil {
		sum := ptr1.Val + ptr2.Val + carry
		newVal := sum % 10
		carry = sum / 10
		ptr1.Val = newVal
		prev = ptr1
		ptr1 = ptr1.Next
		ptr2 = ptr2.Next
	}

	if ptr2 != nil{
		prev.Next = ptr2
		ptr1 = ptr2
	}

	for ptr1 != nil {
		sum := ptr1.Val + carry
		newVal := sum % 10
		carry = sum / 10
		ptr1.Val = newVal
		prev = ptr1
		ptr1 = ptr1.Next
	}

	if carry == 1{
		prev.Next = &ListNode{Val: 1}
	}
	return l1
}
