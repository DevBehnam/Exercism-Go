package thefarm

import "fmt"

type InvalidCowsError struct {
	cows    int
	message string
}

func (err InvalidCowsError) Error() string {
	return fmt.Sprintf("%d cows are invalid: %s", err.cows, err.message)
}

func DivideFood(fc FodderCalculator, cows int) (amount float64, err error) {
	totalAmount, err := fc.FodderAmount(cows)
	if err != nil {
		return
	}
	factor, err := fc.FatteningFactor()
	if err != nil {
		return
	}
	return totalAmount * factor / float64(cows), nil
}

func ValidateInputAndDivideFood(fc FodderCalculator, cows int) (float64, error) {
	if cows < 1 {
		return 0, fmt.Errorf("invalid number of cows")
	}
	return DivideFood(fc, cows)
}

func ValidateNumberOfCows(cows int) error {
	switch {
	case cows < 0:
		return &InvalidCowsError{cows: cows, message: "there are no negative cows"}
	case cows == 0:
		return &InvalidCowsError{cows: cows, message: "no cows don't need food"}
	default:
		return nil
	}
}
