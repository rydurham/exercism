package reverse

// Reverse takes an input string and returns a new string
// with the letters in reverse order.
func Reverse(input string) string {
	var reversed string

	if len(input) == 0 {
		return ""
	}

	for _, r := range input {
		reversed = string(r) + reversed
	}

	return reversed
}
