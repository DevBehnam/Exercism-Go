package isogram

import "strings"

func IsIsogram(word string) bool {
	letters := make(map[rune]struct{})
	for _, r := range strings.ToLower(word) {
		if r == ' ' || r == '-' {
			continue
		}
		_, existed := letters[r]
		if existed {
			return false
		}
		letters[r] = struct{}{}
	}
	return true
}
