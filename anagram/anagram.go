package anagram

import (
	"maps"
	"strings"
)

func Detect(subject string, candidates []string) []string {
	var anagrams []string
	letterCount := getLetterCounts(subject)

	for _, candidate := range candidates {
		if strings.EqualFold(candidate, subject) {
			continue
		}
		if maps.Equal(letterCount, getLetterCounts(candidate)) {
			anagrams = append(anagrams, candidate)
		}
	}

	return anagrams
}

func getLetterCounts(phrase string) map[rune]int {
	letters := make(map[rune]int)
	for _, r := range strings.ToLower(phrase) {
		letters[r] += 1
	}
	return letters
}
