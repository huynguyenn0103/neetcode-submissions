/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */
func isSameTree(p,q *TreeNode)bool{
	if p == nil && q == nil {
		return true
	}
	if p == nil || q == nil || p.Val != q.Val {return false}
	return isSameTree(p.Left, q.Left) && isSameTree(p.Right, q.Right)
}

func isSubtree(root *TreeNode, subRoot *TreeNode) bool {
    return isSameTree(root, subRoot) || (root != nil && (isSubtree(root.Left, subRoot) || isSubtree(root.Right, subRoot)))
}
