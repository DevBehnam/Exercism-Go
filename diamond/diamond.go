package diamond

import (
	"errors"
	"strings"
)

const separator = ' '

func Gen(char byte) (string, error) {
	index := int(char - 'A')

	if index < 0 || index > 25 {
		return "", errors.New("invalid char")
	}
	if index == 0 {
		return "A", nil
	}

	width := 2*index + 1

	lines := make([]string, width)
	letterLine := strings.Builder{}

	// first and last 'A' lines
	for range width / 2 {
		letterLine.WriteRune(separator)
	}
	letterLine.WriteRune('A')
	for range width / 2 {
		letterLine.WriteRune(separator)
	}
	lines[0] = letterLine.String()
	lines[len(lines)-1] = lines[0]

	// middle line (char line)
	letterLine.Reset()
	letterLine.WriteRune(rune('A' + index))
	for range width - 2 {
		letterLine.WriteRune(separator)
	}
	letterLine.WriteRune(rune('A' + index))
	lines[width/2] = letterLine.String()

	// other lines
	for i := 1; i < index; i++ {
		letter := rune('A' + i)
		letterLine.Reset()

		sideSeparators := index - i
		innerSeparators := 2*i - 1

		for range sideSeparators {
			letterLine.WriteRune(separator)
		}

		letterLine.WriteRune(letter)
		for range innerSeparators {
			letterLine.WriteRune(separator)
		}
		letterLine.WriteRune(letter)

		for range sideSeparators {
			letterLine.WriteRune(separator)
		}

		lines[i] = letterLine.String()
		lines[len(lines)-1-i] = lines[i]
	}

	return strings.Join(lines, "\n"), nil
}
