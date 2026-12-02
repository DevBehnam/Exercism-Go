package lineup

import (
	"fmt"
	"strings"
)

func Format(name string, number int) string {
	return fmt.Sprintf("%s, you are the %s customer we serve today. Thank you!", name, ordinal(number))
}

// ordinal returns the ordinal form of the given number. e.g. 21 => 21st
func ordinal(number int) string {
	num := fmt.Sprintf("%d", number)
	switch {
	case strings.HasSuffix(num, "11"), strings.HasSuffix(num, "12"), strings.HasSuffix(num, "13"):
		return num + "th"
	case strings.HasSuffix(num, "1"):
		return num + "st"
	case strings.HasSuffix(num, "2"):
		return num + "nd"
	case strings.HasSuffix(num, "3"):
		return num + "rd"
	default:
		return num + "th"
	}
}
