package eliudseggs

func EggCount(displayValue int) int {
	result := 0
	for displayValue > 0 {
		result += displayValue % 2
		displayValue /= 2
	}
	return result
}
