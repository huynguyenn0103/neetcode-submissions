/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func abs(x int) int{
	if x < 0 {return -x}
	return x
}

func isBalanced(root *TreeNode) bool {
	result := true
    var height func(root *TreeNode) int
	height = func(root *TreeNode) int{
		if root == nil {return 0}
		heightLeft := height(root.Left)
		heightRight := height(root.Right)
		result = result && abs(heightLeft-heightRight) <= 1
		return 1 + max(heightLeft, heightRight)
	}
	height(root)
	return result
}
