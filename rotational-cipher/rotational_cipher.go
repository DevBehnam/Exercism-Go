package rotationalcipher

import (
	"strings"
)

func RotationalCipher(plain string, shiftKey int) string {
	sb := strings.Builder{}

	for _, char := range plain {
		var base rune = 0

		switch {
		case char >= 'a' && char <= 'z':
			base = 'a'
		case char >= 'A' && char <= 'Z':
			base = 'A'
		default:
			sb.WriteRune(char)
			continue
		}

		encryptIndex := (int(char-base) + shiftKey) % 26

		sb.WriteRune(rune(encryptIndex) + base)
	}

	return sb.String()
}
