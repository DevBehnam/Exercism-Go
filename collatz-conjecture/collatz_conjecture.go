package collatzconjecture

import "errors"

func CollatzConjecture(n int) (int, error) {
	if n < 1 {
		return 0, errors.New("n can't be negative")
	}
	for count := 0; ; count++ {
		if n == 1 {
			return count, nil
		}
		if n%2 == 0 {
			n /= 2
		} else {
			n = n*3 + 1
		}
	}
}
