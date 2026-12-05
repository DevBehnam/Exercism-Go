package primefactors

func Factors(n int64) (factors []int64) {
	remaining := n

	for candidate := int64(2); candidate <= remaining/candidate; candidate++ {
		for remaining%candidate == 0 {
			remaining /= candidate
			factors = append(factors, candidate)
		}
	}
	if remaining > 1 {
		factors = append(factors, remaining)
	}

	return factors
}
