package thefarm

import (
	"errors"
	"fmt"
)

func DivideFood(calc FodderCalculator, cows int) (float64, error) {
	amount, err := calc.FodderAmount(cows)
	if err != nil {
		return 0, err
	}
	factor, err := calc.FatteningFactor()
	if err != nil { // было nill
		return 0, err
	}
	foodPerCow := (amount * factor) / float64(cows)
	return foodPerCow, nil
}

func ValidateInputAndDivideFood(calc FodderCalculator, cows int) (float64, error) {
	if cows <= 0 {
		return 0, errors.New("invalid number of cows") // с маленькой буквы
	}
	return DivideFood(calc, cows)
}

type InvalidCowsError struct {
	cows    int
	message string
}

func (e *InvalidCowsError) Error() string {
	return fmt.Sprintf("%d cows are invalid: %s", e.cows, e.message) // добавлен fmt.
}

func ValidateNumberOfCows(cows int) error {
	if cows < 0 {
		return &InvalidCowsError{
			cows:    cows,
			message: "there are no negative cows",
		}
	}
	if cows == 0 {
		return &InvalidCowsError{
			cows:    cows,
			message: "no cows don't need food",
		}
	}
	return nil
}