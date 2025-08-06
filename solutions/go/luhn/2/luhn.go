package luhn

import (
	"errors"
	"unicode"
)

// Luhn represents a Luhn number as a slice of ints
type Luhn []int

// Calculate the sum of the luhn digits, per the formula.
func (l Luhn) sum() int {
	return recursiveLuhnSum(l, len(l)-1, false)
}

// Step through a Luhn number recursively to calculate the sum, per the formula
func recursiveLuhnSum(l Luhn, i int, double bool) int {

	if i < 0 {
		return 0
	}

	number := l[i]

	if double {
		number *= 2

		if number > 9 {
			number -= 9
		}
	}

	return number + recursiveLuhnSum(l, i-1, !double)
}

// IsValid tells us if our number is valid according to the Luhn formula
func (l Luhn) IsValid() bool {
	return l.sum()%10 == 0
}

// Valid tells us if a string represents a valid Luhn number.
func Valid(input string) bool {

	if len(input) <= 1 {
		return false
	}

	luhn, err := parseLuhnString(input)
	if err != nil {
		return false
	}

	return luhn.IsValid()
}

// Parse a string into a Luhn type
func parseLuhnString(input string) (Luhn, error) {
	luhn := Luhn{}

	// a single zero with space is invalid
	if input == " 0" {
		return nil, errors.New("invalid")
	}

	// Loop through the input string and assemble our slice of ints
	for _, char := range input {
		if unicode.IsNumber(char) {
			luhn = append(luhn, int(char-'0'))
		} else if char == ' ' {
			continue
		} else {
			return nil, errors.New("invalid")
		}
	}

	return luhn, nil
}
