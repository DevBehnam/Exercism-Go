package acronym

import "strings"

// Abbreviate returns the acronym of the given phrase
func Abbreviate(s string) string {
	sb := strings.Builder{}
	newWord := true
	for _, r := range strings.ToUpper(s) {
		if r == ' ' || r == '-' {
			newWord = true
			continue
		}
		if newWord && r >= 'A' && r <= 'Z' {
			sb.WriteRune(r)
			newWord = false
		}
	}
	return sb.String()
}
