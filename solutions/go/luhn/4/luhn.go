/*
Package luhn determines whether or not a number is valid
per the Luhn formula:
https://en.wikipedia.org/wiki/Luhn_algorithm
*/
package luhn

import (
	"errors"
)

// Luhn represents a Luhn number as a slice of ints
type Luhn struct {
	numbers []int
}

// Valid tells us if a string represents a valid Luhn number.
func Valid(input string) bool {
	luhn := Luhn{}
	err := luhn.parseString(input)
	if err != nil {
		return false
	}

	return luhn.isValid()
}

// Parse a string into a Luhn type
func (l *Luhn) parseString(input string) error {
	// Loop through the input string and assemble our slice of ints
	for _, char := range input {
		// Spaces will be skipped.
		if char == ' ' {
			continue
		}

		// We won't accept non-digit characters
		if char-'0' < 0 || char-'0' > 9 {
			return errors.New("invalid")
		}

		l.numbers = append(l.numbers, int(char-'0'))
	}

	return nil
}

// isValid tells us if our number is valid according to the Luhn formula
func (l Luhn) isValid() bool {
	return l.sum()%10 == 0 && len(l.numbers) > 1
}

// Calculate the sum of the luhn digits, per the formula.
func (l Luhn) sum() int {
	return l.recursiveLuhnSum(len(l.numbers)-1, false, 0)
}

// Step through a Luhn number recursively to calculate the sum, per the formula
func (l Luhn) recursiveLuhnSum(i int, double bool, sum int) int {
	if i < 0 {
		return sum
	}

	number := l.numbers[i]

	if double {
		number *= 2

		if number > 9 {
			number -= 9
		}
	}

	return l.recursiveLuhnSum(i-1, !double, sum+number)
}
