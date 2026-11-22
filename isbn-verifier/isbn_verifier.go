package isbnverifier

import "strconv"

func IsValidISBN(isbn string) bool {
	sum := 0
	multiplier := 10
	count := 0

	for _, char := range isbn {
		if char == '-' {
			continue
		}

		digit, err := strconv.Atoi(string(char))
		if char == 'X' && count == 9 {
			digit = 10
		} else if err != nil {
			return false
		}

		sum += digit * multiplier
		multiplier--
		count++
	}

	return count == 10 && sum%11 == 0
}
