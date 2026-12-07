package sieve

func Sieve(limit int) (result []int) {
	numbers := make([]int, 0, limit-1)
	markedNumbers := make(map[int]struct{})

	for i := 2; i <= limit; i++ {
		numbers = append(numbers, i)
	}

	for _, number := range numbers {
		if _, marked := markedNumbers[number]; marked {
			continue
		}

		result = append(result, number)

		for i := 2 * number; i <= limit; i += number {
			markedNumbers[i] = struct{}{}
		}
	}

	return result
}
