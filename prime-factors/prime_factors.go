package primefactors

func Factors(n int64) (factors []int64) {
	remaining := n
	var candidate int64 = 2

	for remaining > 1 {
		if remaining%candidate != 0 {
			candidate += 1
			continue
		}
		remaining /= candidate
		factors = append(factors, candidate)
	}

	return factors
}
