/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func kthSmallest(root *TreeNode, k int) int {
    count := 0
	var result int
	var traverse func (node *TreeNode)
	traverse = func(node *TreeNode){
		if node == nil {
			return
		}
		traverse(node.Left)
		count++
		if count == k {
			result = node.Val
			return
		}
		traverse(node.Right)
	}
	traverse(root)
	return result
}
