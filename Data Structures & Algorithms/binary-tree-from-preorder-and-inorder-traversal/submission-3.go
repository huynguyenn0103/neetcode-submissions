/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func buildTree(preorder []int, inorder []int) *TreeNode {
	mapIdxByVal := make(map[int]int)
	for idx, val := range inorder{
		mapIdxByVal[val]=idx
	}
	curIdx := 0
	var buildTree func(left, right int) *TreeNode
	buildTree = func(left, right int) *TreeNode{
		if left > right {return nil}
		val := preorder[curIdx]
		idxOfVal := mapIdxByVal[val]
		curIdx++
		node := &TreeNode{Val: val}
		node.Left = buildTree(left, idxOfVal-1)
		node.Right = buildTree(idxOfVal+1, right)
		return node
	}
	return buildTree(0, len(preorder)-1)
}
