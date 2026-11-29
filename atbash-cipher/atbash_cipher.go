package atbashcipher

import "strings"

const letters = "abcdefghijklmnopqrstuvwxyz"

func Atbash(s string) string {
	sb := strings.Builder{}
	wroteChars := 0

	for _, r := range strings.ToLower(s) {
		if r == ' ' {
			continue
		}
		if r <= 'z' && r >= 'a' {
			letterIndex := strings.IndexRune(letters, r)
			encryptIndex := 25 - letterIndex
			sb.WriteByte(letters[encryptIndex])
			wroteChars += 1
		} else if r >= '0' && r <= '9' {
			sb.WriteRune(r)
			wroteChars += 1
		} else {
			continue
		}

		if split := wroteChars%5 == 0; split {
			sb.WriteRune(' ')
		}
	}

	return strings.TrimSuffix(sb.String(), " ")
}
