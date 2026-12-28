/**
 * Definition for a Node.
 * type Node struct {
 *     Val int
 *     Next *Node
 *     Random *Node
 * }
 */

func copyRandomList(head *Node) *Node {
    idxByNode := make(map[*Node]int)
	newNodes := make([]*Node, 0)

	var newHead, newCur *Node
	idx := 0

	for cur := head; cur != nil; cur = cur.Next {
		newNode := &Node{Val: cur.Val}

		idxByNode[cur]=idx
		newNodes = append(newNodes, newNode)

		if newHead == nil {
			newHead = newNode
			newCur = newNode
		} else {
			newCur.Next = newNode
			newCur = newCur.Next
		}

		idx++
	}

	newCur = newHead
	for cur := head; cur != nil; cur = cur.Next {
		randomNode := cur.Random
		if randomNode != nil {
			idxOfRandomNode := idxByNode[randomNode]
			newCur.Random = newNodes[idxOfRandomNode]
		}
		newCur = newCur.Next
	}

	return newHead
}
