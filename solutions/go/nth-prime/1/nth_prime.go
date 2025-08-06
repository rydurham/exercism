package prime

// Nth returns the nth prime number.
func Nth(n int) (int, bool) {

	// Ensure n is a positive integer greater than zero
	if n < 1 {
		return 0, false
	}

	// generate a slice of n prime numbers
	primes := []int{}
	i := 0
	for {
		i++
		if isPrime(i) {
			primes = append(primes, i)
		}

		if len(primes) == n {
			break
		}
	}

	// Return the final prime number
	return primes[len(primes)-1], true
}

// Is a given integer prime?
func isPrime(n int) bool {

	if n <= 1 {
		return false
	}

	for i := 2; i < n; i++ {
		if n%i == 0 {
			return false
		}
	}

	return true
}
