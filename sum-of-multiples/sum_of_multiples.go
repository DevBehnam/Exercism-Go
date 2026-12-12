package sumofmultiples

func SumMultiples(limit int, divisors ...int) int {
	added := make(map[int]struct{})

	for _, div := range divisors {
		if div < 1 {
			continue
		}

		for multi := div; multi < limit; multi += div {
			added[multi] = struct{}{}
		}
	}

	total := 0

	for number := range added {
		total += number
	}

	return total
}
