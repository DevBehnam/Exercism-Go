package largestseriesproduct

import "fmt"

func LargestSeriesProduct(digits string, span int) (int64, error) {
	l := len(digits)
	if span < 1 {
		return 0, fmt.Errorf("invalid span %d", span)
	}
	if span > l {
		return 0, fmt.Errorf("%d is bigger than the len(digits)", span)
	}

	numbers, err := toNumbers(digits)
	if err != nil {
		return 0, err
	}

	var result int64 = 0

	for index := 0; index+span <= len(numbers); index++ {
		p := product(numbers[index : index+span])
		if p > result {
			result = p
		}
	}

	return result, nil
}

func toNumbers(digits string) ([]int64, error) {
	result := make([]int64, 0, len(digits))

	for _, r := range digits {
		if r < '0' || r > '9' {
			return result, fmt.Errorf("%q is not a number", r)
		}

		result = append(result, int64(r-'0'))
	}

	return result, nil
}

func product(numbers []int64) int64 {
	if len(numbers) == 0 {
		return 0
	}

	var result int64 = 1

	for _, num := range numbers {
		result *= num
	}

	return result
}
