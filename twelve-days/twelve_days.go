package twelvedays

import "strings"

var ordinal = map[int]string{
	1: "first", 2: "second", 3: "third", 4: "fourth",
	5: "fifth", 6: "sixth", 7: "seventh", 8: "eighth",
	9: "ninth", 10: "tenth", 11: "eleventh", 12: "twelfth",
}

var gifts = map[int]string{
	1:  "a Partridge in a Pear Tree",
	2:  "two Turtle Doves",
	3:  "three French Hens",
	4:  "four Calling Birds",
	5:  "five Gold Rings",
	6:  "six Geese-a-Laying",
	7:  "seven Swans-a-Swimming",
	8:  "eight Maids-a-Milking",
	9:  "nine Ladies Dancing",
	10: "ten Lords-a-Leaping",
	11: "eleven Pipers Piping",
	12: "twelve Drummers Drumming",
}

func Verse(i int) string {
	if i > 12 || i < 1 {
		return ""
	}

	sb := strings.Builder{}

	sb.WriteString("On the ")
	sb.WriteString(ordinal[i])
	sb.WriteString(" day of Christmas my true love gave to me: ")

	for index := i; index > 1; index-- {
		sb.WriteString(gifts[index])
		sb.WriteString(", ")
	}

	if i > 1 {
		sb.WriteString("and ")
	}

	sb.WriteString(gifts[1])
	sb.WriteRune('.')

	return sb.String()
}

func Song() string {
	sb := strings.Builder{}

	for i := 1; i < 13; i++ {
		sb.WriteString(Verse(i))
		sb.WriteRune('\n')
	}

	return sb.String()[:sb.Len()-1]
}
