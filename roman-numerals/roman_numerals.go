package romannumerals

import (
	"errors"
	"strings"
)

var romanNumber = map[int]string{
	1:    "I",
	4:    "IV",
	5:    "V",
	9:    "IX",
	10:   "X",
	40:   "XL",
	50:   "L",
	90:   "XC",
	100:  "C",
	400:  "CD",
	500:  "D",
	900:  "CM",
	1000: "M",
}
var numbers = []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}

func ToRomanNumeral(input int) (string, error) {
	if input < 1 || input > 3999 {
		return "", errors.New("invalid input")
	}

	sb := strings.Builder{}

	for _, number := range numbers {
		result := input / number
		if result < 1 {
			continue
		}

		for range result {
			sb.WriteString(romanNumber[number])
		}

		input %= number
	}

	return sb.String(), nil
}
