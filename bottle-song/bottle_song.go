package bottlesong

import (
	"fmt"
	"strings"
)

var numbers = map[int]string{
	10: "Ten", 9: "Nine", 8: "Eight",
	7: "Seven", 6: "Six", 5: "Five",
	4: "Four", 3: "Three", 2: "Two",
	1: "One", 0: "No",
}

func Recite(startBottles, takeDown int) []string {
	result := make([]string, 0, takeDown*5)
	for range takeDown {
		result = append(result, getVerse(startBottles)...)
		startBottles -= 1
	}
	return result[:len(result)-1]
}

func getVerse(bottleCount int) []string {
	return []string{
		fmt.Sprintf("%s green %s hanging on the wall,", numbers[bottleCount], getNoun(bottleCount)),
		fmt.Sprintf("%s green %s hanging on the wall,", numbers[bottleCount], getNoun(bottleCount)),
		"And if one green bottle should accidentally fall,",
		fmt.Sprintf("There'll be %s green %s hanging on the wall.", strings.ToLower(numbers[bottleCount-1]), getNoun(bottleCount-1)),
		"",
	}
}

func getNoun(bottleCount int) string {
	if bottleCount == 1 {
		return "bottle"
	}
	return "bottles"
}
