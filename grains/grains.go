package grains

import "fmt"

func Square(number int) (uint64, error) {
	if number < 1 || number > 64 {
		return 0, fmt.Errorf("invalid square number %d", number)
	}
	grains := getGrains()
	return grains[number-1], nil
}

func Total() uint64 {
	var sum uint64 = 0
	for _, count := range getGrains() {
		sum += count
	}
	return sum
}

func getGrains() [64]uint64 {
	result := [64]uint64{}
	result[0] = 1
	for i := 1; i < 64; i++ {
		result[i] = result[i-1] * 2
	}
	return result
}
