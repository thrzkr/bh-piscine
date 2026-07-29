package piscine

func printOrderTraversal(root *TreeNode, niveau int, fn interface{}) {
	if root == nil {
		return
	}
	if niveau == 1 {
		if callback, ok := fn.(func(...interface{}) (int, error)); ok {
			callback(root.Data)
		} else if callback, ok := fn.(func(string)); ok {
			callback(root.Data)
		}
	} else if niveau > 1 {
		printOrderTraversal(root.Left, niveau-1, fn)
		printOrderTraversal(root.Right, niveau-1, fn)
	}
}

func BTreeApplyByLevel(root *TreeNode, fn interface{}) {
	h := BTreeLevelCount(root)
	for i := 1; i <= h; i++ {
		printOrderTraversal(root, i, fn)
	}
}
