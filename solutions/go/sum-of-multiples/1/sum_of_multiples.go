package summultiples

// SumMultiples calculates the sum of all multiples of the provided
// divisors up to the indicated limit.
func SumMultiples(limit int, divisors ...int) int {
	multiples := []int{}

	for i := 1; i < limit; i++ {

		if isMultiple(i, divisors) {
			multiples = append(multiples, i)
		}
	}

	return sum(multiples)
}

// Determine if a number is a multiple of all the provided divisors
func isMultiple(number int, divisors []int) bool {

	for _, divisor := range divisors {
		if divisor == 0 && number != 0 {
			return false
		}

		if number%divisor == 0 {
			return true
		}
	}

	return false
}

// Calculate the sum of a slice of ints
func sum(numbers []int) int {
	sum := 0
	for _, n := range numbers {
		sum += n
	}

	return sum
}
