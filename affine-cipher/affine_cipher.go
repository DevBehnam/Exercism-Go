package affinecipher

import (
	"errors"
	"strings"
)

func Encode(text string, a, b int) (string, error) {
	a = mod(a, 26)
	b = mod(b, 26)

	if gcd(a, 26) != 1 {
		return "", errors.New("a is not coprime with 26")
	}

	sb := strings.Builder{}
	separate := 0

	for _, char := range strings.ToLower(text) {
		switch {
		case char >= 'a' && char <= 'z':
			sb.WriteRune(encryptRune(char, a, b))
		case char >= '0' && char <= '9':
			sb.WriteRune(char)
		default:
			continue
		}

		separate += 1

		if separate == 5 {
			sb.WriteRune(' ')
			separate = 0
		}
	}

	return strings.TrimSpace(sb.String()), nil
}

func Decode(text string, a, b int) (string, error) {
	a = mod(a, 26)
	b = mod(b, 26)

	if gcd(a, 26) != 1 {
		return "", errors.New("a is not coprime with 26")
	}

	sb := strings.Builder{}

	inverseA := 0
	for i := 1; i < 26; i++ {
		if a*i%26 == 1 {
			inverseA = i
			break
		}
	}

	for _, char := range strings.ToLower(text) {
		switch {
		case char >= 'a' && char <= 'z':
			sb.WriteRune(decryptRune(char, inverseA, b))
		case char >= '0' && char <= '9':
			sb.WriteRune(char)
		default:
			continue
		}
	}

	return sb.String(), nil
}

func gcd(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}

	return a
}

func mod(a, m int) int {
	a %= m

	if a < 0 {
		a += m
	}

	return a
}

func encryptRune(r rune, a, b int) rune {
	index := int(r - 'a')
	encIndex := mod(a*index+b, 26)
	return rune('a' + encIndex)
}

func decryptRune(r rune, inverseA, b int) rune {
	encIndex := int(r - 'a')
	index := mod(inverseA*(encIndex-b), 26)
	return rune('a' + index)
}
