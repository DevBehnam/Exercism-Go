package luhn

import (
	"strconv"
	"strings"
)

func Valid(id string) bool {
	id = strings.TrimSpace(id)
	if id == "0" {
		return false
	}

	double := false
	sum := 0
	for i := len(id) - 1; i >= 0; i-- {
		char := string(id[i])
		if char == " " {
			continue
		}
		digit, err := strconv.Atoi(char)
		if err != nil {
			return false
		}
		if double {
			digit *= 2
		}
		if digit > 9 {
			digit -= 9
		}
		sum += digit
		double = !double
	}

	return sum%10 == 0
}
