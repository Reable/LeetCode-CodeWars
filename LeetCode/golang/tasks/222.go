package tasks

type TreeNode222 struct {
	Val   int
	Left  *TreeNode222
	Right *TreeNode222
}

func CountNodes222(root *TreeNode222) int {
	if root == nil {
		return 0
	}

	lenLeft := checkLeftNodes222(root)
	lenRight := checkRightNodes222(root)

	if lenLeft == lenRight {
		return (1 << (lenLeft + 1)) - 1
	}

	return 1 + CountNodes222(root.Left) + CountNodes222(root.Right)
}

func checkLeftNodes222(root *TreeNode222) int {
	res := 0

	threeCopy := root

	for threeCopy.Left != nil {
		res++
		threeCopy = threeCopy.Left
	}

	return res
}

func checkRightNodes222(root *TreeNode222) int {
	res := 0

	threeCopy := root

	for threeCopy.Right != nil {
		res++
		threeCopy = threeCopy.Right
	}

	return res
}
