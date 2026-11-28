package rnatranscription

import "strings"

var nuMap = map[rune]rune{
	'G': 'C',
	'C': 'G',
	'T': 'A',
	'A': 'U',
}

func ToRNA(dna string) string {
	sb := strings.Builder{}
	for _, r := range dna {
		if rna, exists := nuMap[r]; exists {
			sb.WriteRune(rna)
		}
	}
	return sb.String()
}
