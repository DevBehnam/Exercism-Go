package bafflingbirthdays

import (
	"math/rand"
	"time"
)

func SharedBirthday(dates []time.Time) bool {
	for i := 0; i < len(dates)-1; i++ {
		first := dates[i]

		for j := i + 1; j < len(dates); j++ {
			second := dates[j]

			if first.Month() == second.Month() && first.Day() == second.Day() {
				return true
			}
		}
	}

	return false
}

func RandomBirthdates(size int) []time.Time {
	result := make([]time.Time, 0, size)

	for range size {
		result = append(result, randomDate())
	}

	return result
}

func EstimatedProbability(size int) float64 {
	noSharedBirthday := 1.0

	for i := range size {
		noSharedBirthday *= float64(365-i) / 365
	}

	return (1 - noSharedBirthday) * 100
}

func randomDate() time.Time {
	randMonth := time.Month(1 + rand.Intn(12))

	var lastDay int
	switch randMonth {
	case time.April, time.June, time.September, time.November:
		lastDay = 30
	case time.February:
		lastDay = 28
	default:
		lastDay = 31
	}

	randDay := 1 + rand.Intn(lastDay)

	return time.Date(2026, randMonth, randDay, 0, 0, 0, 0, time.UTC)
}
