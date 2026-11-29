package tasks

func FindWords500(words []string) []string {

	result := make([]string, 0)
	keyboard := make(map[byte]int)

	rows := []string{
		"qwertyuiopQWERTYUIOP",
		"asdfghjklASDFGHJKL",
		"zxcvbnmZXCVBNM",
	}

	for i, row := range rows {
		for j := 0; j < len(row); j++ {
			keyboard[row[j]] = i + 1
		}
	}

	for _, word := range words {
		if len(word) == 0 {
			continue
		}

		row := keyboard[word[0]]
		if row == 0 {
			continue
		}

		valid := true

		for i := 1; i < len(word); i++ {
			if keyboard[word[i]] != row {
				valid = false
				break
			}
		}

		if valid {
			result = append(result, word)
		}
	}

	return result
}
