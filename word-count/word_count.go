package wordcount

import "strings"

type Frequency map[string]int

func WordCount(phrase string) Frequency {
	freq := Frequency{}
	chars := []rune(strings.ToLower(phrase))

	for start := 0; start < len(chars); {
		char := chars[start]

		if isSeparator(char) {
			start += 1
			continue
		}

		stop := len(chars)

		for i := start; i < len(chars); i++ {
			r := chars[i]

			if r == '\'' && i < len(chars)-1 {
				next := chars[i+1]
				if !isSeparator(next) {
					continue
				}
			}

			if isSeparator(r) {
				stop = i
				break
			}
		}

		word := string(chars[start:stop])
		freq[word] += 1
		start = stop
	}

	return freq
}

func isSeparator(r rune) bool {
	return (r < 'a' || r > 'z') && (r < '0' || r > '9')
}
