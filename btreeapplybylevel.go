package piscine

func printOrderTraversal(root *TreeNode, niveau int, fn func(string)) {
	if root == nil {
		return
	}
	if niveau == 1 {
		fn(root.Data)
	} else if niveau > 1 {
		printOrderTraversal(root.Left, niveau-1, fn)
		printOrderTraversal(root.Right, niveau-1, fn)
	}
}

// BTreeApplyByLevel traverses the tree level by level
func BTreeApplyByLevel(root *TreeNode, fn func(string)) {
	h := BTreeLevelCount(root)
	for i := 1; i <= h; i++ {
		printOrderTraversal(root, i, fn)
	}
}
