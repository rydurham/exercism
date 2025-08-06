package isogram

import (
	"strings"
)

// IsIsogram tells us if an input string is an isogram;
// a word in which each letter appears only once.
func IsIsogram(input string) bool {
	letters := make(map[rune]bool)

	// Map out each letter in the input string to
	// see if it is present more than once.
	for _, letter := range strings.ToLower(input) {
		if letter >= 'a' && letter <= 'z' {

			if letters[letter] {
				return false
			}

			letters[letter] = true
		}
	}

	return true
}
