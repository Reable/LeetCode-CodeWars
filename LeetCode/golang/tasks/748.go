package tasks

import (
	"math"
	"unicode"
)

func ShortestCompletingWord748(licensePlate string, words []string) string {
	licensePlateMap, wordsMap := prepareData(licensePlate, words)

	for char, count := range licensePlateMap {
		for i := range wordsMap {
			_, ok := wordsMap[i][char]
			if !ok {
				delete(wordsMap, i)
				continue
			}

			if wordsMap[i][char] < count {
				delete(wordsMap, i)
			}
		}
	}

	minId := -1
	minWord := math.MaxInt

	for i := range len(words) {
		_, ok := wordsMap[i]
		if ok && len(words[i]) < minWord {
			minWord = len(words[i])
			minId = i
		}
	}
	return words[minId]
}

func prepareData(licensePlate string, words []string) (map[rune]int, map[int]map[rune]int) {
	licensePlateMap := make(map[rune]int)
	for _, word := range licensePlate {
		if unicode.IsLetter(word) {
			licensePlateMap[unicode.ToLower(word)]++
		}
	}

	wordsMap := make(map[int]map[rune]int, len(words))
	for i, word := range words {
		wordsMap[i] = make(map[rune]int)

		for _, letter := range word {
			if unicode.IsLetter(letter) {
				wordsMap[i][unicode.ToLower(letter)]++
			}
		}
	}

	return licensePlateMap, wordsMap
}
