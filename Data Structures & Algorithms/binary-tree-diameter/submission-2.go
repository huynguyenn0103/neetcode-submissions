/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func diameterOfBinaryTree(root *TreeNode) int {
	result := 0

	var height func(root *TreeNode)int
	height = func(root *TreeNode)int{
		if root == nil {return 0}
		heightLeft := height(root.Left)
		heightRight := height(root.Right)
		result = max(result, heightLeft + heightRight)
		return 1 + max(heightLeft, heightRight)
	}
	height(root)
	return result
}
