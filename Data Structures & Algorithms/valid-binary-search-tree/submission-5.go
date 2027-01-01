/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isValidBST(root *TreeNode) bool {
    var isValidWithMaxAndMin func(node *TreeNode, minVal, maxVal int)bool
	isValidWithMaxAndMin = func(node *TreeNode, minVal, maxVal int)bool{
		if node == nil {return true}
		if node.Val <= minVal || node.Val >= maxVal {return false}
		return isValidWithMaxAndMin(node.Left, minVal, node.Val) &&
				isValidWithMaxAndMin(node.Right, node.Val, maxVal)
	}
	return isValidWithMaxAndMin(root, -math.MaxInt, math.MaxInt)
}
