package diffsquares

import (
	"math"
)

// SquareOfSum calculates the square of the sum of n natural numbers.
func SquareOfSum(n int) int {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += i
	}

	return int(math.Pow(float64(sum), 2))
}

// SumOfSquares calculates the sum of all squares for natural numbers up to n.
func SumOfSquares(n int) int {
	sum := 0
	for i := 1; i <= n; i++ {
		sum += int(math.Pow(float64(i), 2))
	}

	return sum
}

// Difference calculates the difference between the "sum of squares"
// and the "square of sums" for a given integer n.
func Difference(n int) int {
	return SquareOfSum(n) - SumOfSquares(n)
}
