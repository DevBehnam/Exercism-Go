package proverb

import (
	"fmt"
)

func Proverb(rhyme []string) []string {
	result := make([]string, 0, len(rhyme))

	for i := 0; i < len(rhyme)-1; i++ {
		result = append(result, fmt.Sprintf("For want of a %s the %s was lost.", rhyme[i], rhyme[i+1]))
	}

	if len(rhyme) > 0 {
		result = append(result, fmt.Sprintf("And all for the want of a %s.", rhyme[0]))
	}

	return result
}
