package resistorcolorduo

var colorsMap = map[string]int{
	"black": 0, "brown": 1, "red": 2, "orange": 3, "yellow": 4,
	"green": 5, "blue": 6, "violet": 7, "grey": 8, "white": 9,
}

// Value returns the resistance value of a resistor with a given colors.
func Value(colors []string) int {
	first, exists := colorsMap[colors[0]]
	if !exists {
		panic("invalid color")
	}

	second, exists := colorsMap[colors[1]]
	if !exists {
		panic("invalid color")
	}

	return first*10 + second
}
