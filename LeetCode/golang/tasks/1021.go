package tasks

import "strings"

func RemoveOuterParentheses1021(s string) string {
	result := strings.Builder{}
	lvl := 0

	for i := 0; i < len(s); i++ {
		if s[i] == '(' {
			if lvl > 0 {
				result.WriteRune('(')
			}
			lvl++
		} else {
			lvl--

			if lvl > 0 {
				result.WriteRune(')')
			}
		}
	}

	return result.String()
}
