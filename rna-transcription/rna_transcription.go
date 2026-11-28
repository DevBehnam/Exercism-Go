package rnatranscription

var nuMap = map[rune]rune{
	'G': 'C',
	'C': 'G',
	'T': 'A',
	'A': 'U',
}

func ToRNA(dna string) string {
	res := make([]rune, 0, len(dna))
	for _, r := range dna {
		if rna, exists := nuMap[r]; exists {
			res = append(res, rna)
		}
	}
	return string(res)
}
