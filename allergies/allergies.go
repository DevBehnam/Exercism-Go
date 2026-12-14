package allergies

import (
	"math/bits"
)

var valueAllergies = map[uint]string{
	1:   "eggs",
	2:   "peanuts",
	4:   "shellfish",
	8:   "strawberries",
	16:  "tomatoes",
	32:  "chocolate",
	64:  "pollen",
	128: "cats",
}

func Allergies(allergies uint) []string {
	result := make([]string, 0, len(valueAllergies))
	normalizeAllergies(&allergies)

	for i := uint(128); i > 0; i /= 2 {
		if allergies/i == 1 {
			allergies -= i
			result = append(result, valueAllergies[i])
		}
	}

	return result
}

func AllergicTo(allergies uint, allergen string) bool {
	normalizeAllergies(&allergies)

	for val := uint(128); val > 0; val /= 2 {
		if allergies/val != 1 {
			continue
		}

		if valueAllergies[val] == allergen {
			return true
		}

		allergies -= val
	}

	return false
}

func normalizeAllergies(allergies *uint) {
	if *allergies == 0 {
		return
	}

	shift := bits.Len(*allergies) - 1
	closestPowerOfTwo := uint(1 << shift)

	for i := closestPowerOfTwo; i > 128; i /= 2 {
		if *allergies/i == 1 {
			*allergies -= i
		}
	}
}
