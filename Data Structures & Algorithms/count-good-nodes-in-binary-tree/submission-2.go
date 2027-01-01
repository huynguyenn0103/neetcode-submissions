/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func goodNodes(root *TreeNode) int {
	result := 0
    var traverseWithMax func(node *TreeNode, maxVal int)
	traverseWithMax = func(node *TreeNode, maxVal int){
		if node == nil {return}
		if node.Val >= maxVal {
			result++
		}
		traverseWithMax(node.Left, max(node.Val, maxVal))
		traverseWithMax(node.Right, max(node.Val, maxVal))
	}
	traverseWithMax(root, -math.MaxInt)
	return result
}
