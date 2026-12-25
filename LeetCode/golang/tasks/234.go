package tasks

func IsPalindrome234_v1(head *ListNode) bool {
	stack := make([]int, 0)

	for head != nil {
		stack = append(stack, head.Val)
		head = head.Next
	}

	l, r := 0, len(stack)-1
	for l < r {
		if stack[l] != stack[r] {
			return false
		}
		l++
		r--
	}

	return true
}

func IsPalindrome234_v2(head *ListNode) bool {
	s, f := head, head
	for f != nil && f.Next != nil {
		s, f = s.Next, f.Next.Next
	}

	var prev *ListNode
	for s != nil {
		s.Next, prev, s = prev, s, s.Next
	}

	a, b := head, prev
	for b != nil {
		if a.Val != b.Val {
			return false
		}
		a, b = a.Next, b.Next
	}

	return true
}
