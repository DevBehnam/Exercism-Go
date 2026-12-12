package squareroot

import "errors"

func SquareRoot(number int) (int, error) {
	if number < 0 {
		return 0, errors.New("can't calculate the square root of a negative number")
	} else if number < 2 {
		return number, nil
	}

	var result int

	for i := 2; i <= number/i; i++ {
		if i*i == number {
			result = i
			break
		}
	}

	return result, nil
}
