package pangram

import "strings"

func IsPangram(str string) bool {
	letterSet := make(map[rune]bool)
	for _, c := range strings.ToLower(str) {
		if c >= 'a' && c <= 'z' {
			letterSet[c] = true
		}
	}
	return len(letterSet) == 26
}
