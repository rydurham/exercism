package accumulate

// Accumulate accepts a slice of strings and an anonymous
// function. It returns a new slice containing the result
// of running the function against each member of the
// original slice.
func Accumulate(given []string, f func(string) string) []string {
	var result []string

	for _, word := range given {
		result = append(result, f(word))
	}

	return result
}
