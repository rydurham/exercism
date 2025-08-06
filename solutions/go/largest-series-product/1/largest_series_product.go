package lsproduct

import (
	"errors"
	"strconv"
	"unicode"
)

// LargestSeriesProduct determines the largest product of
// N consecutive digits in a string of numbers.
func LargestSeriesProduct(digits string, span int) (int, error) {
	products := []int{}

	if !containsOnlyNumbers(digits) {
		return 0, errors.New("digits input must only contain digits")
	}

	if span > len(digits) {
		return 0, errors.New("span must be smaller than string length")
	}

	if len(digits) == 0 {
		return 1, nil
	}

	if span == 0 {
		return 1, nil
	}

	if span < 0 {
		return 0, errors.New("span must be greater than zero")
	}

	for i := 0; i < len(digits); i++ {
		if i > len(digits)-span {
			continue
		}
		products = append(products, product(digits[i:i+span]))
	}

	return max(products), nil
}

func max(set []int) int {
	max := set[0]
	for _, value := range set {
		if value > max {
			max = value
		}
	}
	return max
}

func product(set string) int {

	if len(set) == 0 {
		return 1
	}

	number, err := strconv.Atoi(set[0:1])
	if err != nil {
		panic(err)
	}

	return number * product(set[1:])
}

// Does our digit string contain only numbers?
func containsOnlyNumbers(digits string) bool {
	for _, r := range digits {
		if !unicode.IsDigit(r) {
			return false
		}
	}

	return true
}
