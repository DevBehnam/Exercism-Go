package nthprime

import (
	"fmt"
)

// Nth returns the nth prime number. An error must be returned if the nth prime number can't be calculated ('n' is equal or less than zero)
func Nth(n int) (int, error) {
	if n < 1 {
		return 0, fmt.Errorf("nth prime number can't be calculated")
	}
	if n == 1 {
		return 2, nil
	}

	count := 1
	lastPrime := 2

	for i := 3; count < n; i++ {
		if isPrime(i) {
			count += 1
			lastPrime = i
		}
	}

	return lastPrime, nil
}

func isPrime(num int) bool {
	if num < 2 {
		return false
	}

	for i := 2; i*i <= num; i++ {
		if num%i == 0 {
			return false
		}
	}

	return true
}
