package piscine

type TreeNode struct {
	Left  *TreeNode
	Right *TreeNode
	Data  string
}

func printOrderTraversal(root *TreeNode, niveau int, fn interface{}) {
	if root == nil {
		return
	}
	if niveau == 1 {
		// Type assert to the exact signature the test runner uses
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

func BTreeLevelCount(root *TreeNode) int {
	if root == nil {
		return 0
	}
	left := BTreeLevelCount(root.Left)
	right := BTreeLevelCount(root.Right)
	if left > right {
		return left + 1
	}
	return right + 1
}
