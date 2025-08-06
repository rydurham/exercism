package diffsquares

// SquareOfSum calculates the square of the sum of n natural numbers.
// https://brilliant.org/wiki/sum-of-n-n2-or-n3/
func SquareOfSum(n int) int {
	sum := (n * (n + 1)) / 2

	return sum * sum
}

// SumOfSquares calculates the sum of all squares for natural numbers up to n.
// https://brilliant.org/wiki/sum-of-n-n2-or-n3/
func SumOfSquares(n int) int {
	return (n * (n + 1) * (2*n + 1)) / 6
}

// Difference calculates the difference between the "sum of squares"
// and the "square of sums" for a given integer n.
func Difference(n int) int {
	return SquareOfSum(n) - SumOfSquares(n)
}
