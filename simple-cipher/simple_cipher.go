package cipher

import (
	"regexp"
	"strings"
)

type shift byte
type vigenere string

var allAReg = regexp.MustCompile(`^a+$`)
var allLower = regexp.MustCompile(`^[a-z]+$`)

func NewCaesar() Cipher {
	return NewShift(3)
}

func NewShift(distance int) Cipher {
	if distance == 0 || distance > 25 || distance < -25 {
		return nil
	}

	var result shift

	if distance > 0 {
		result = shift(distance)
	} else {
		result = shift(distance + 26)
	}

	return result
}

func (c shift) Encode(input string) string {
	sb := strings.Builder{}

	for _, char := range strings.ToLower(input) {
		if char < 'a' || char > 'z' {
			continue
		}

		sb.WriteRune(encrypt(char, int(c)))
	}

	return sb.String()
}

func (c shift) Decode(input string) string {
	sb := strings.Builder{}

	for _, char := range input {
		if char < 'a' || char > 'z' {
			continue
		}

		sb.WriteRune(decrypt(char, int(c)))
	}

	return sb.String()
}

func NewVigenere(key string) Cipher {
	if allAReg.MatchString(key) || !allLower.MatchString(key) {
		return nil
	}

	return vigenere(key)
}

func (v vigenere) Encode(input string) string {
	sb := strings.Builder{}
	keys := []rune(v)

	charCount := 0
	for _, char := range strings.ToLower(input) {
		if char < 'a' || char > 'z' {
			continue
		}

		key := keys[charCount%len(keys)]
		shift := int(key - 'a')
		sb.WriteRune(encrypt(char, shift))

		charCount += 1
	}

	return sb.String()
}

func (v vigenere) Decode(input string) string {
	sb := strings.Builder{}
	keys := []rune(v)

	for index, char := range input {
		if char < 'a' || char > 'z' {
			continue
		}

		key := keys[index%len(keys)]
		shift := int(key - 'a')
		sb.WriteRune(decrypt(char, shift))
	}

	return sb.String()
}

func encrypt(r rune, shift int) rune {
	index := (int(r-'a') + shift) % 26
	if index < 0 {
		index += 26
	}

	return 'a' + rune(index)
}

func decrypt(r rune, shift int) rune {
	index := (int(r-'a') - shift) % 26
	if index < 0 {
		index += 26
	}

	return 'a' + rune(index)
}
