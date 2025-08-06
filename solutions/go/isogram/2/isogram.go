package isogram

import (
	"strings"
)

// IsIsogram tells us if an input string is an isogram;
// a word in which each letter appears only once.
func IsIsogram(input string) bool {
	letters := make(map[rune]int)

	// Generate a letter count
	for _, letter := range strings.ToLower(input) {
		if letter >= 'a' && letter <= 'z' {
			_, exists := letters[letter]

			// If we have already counted this letter
			// then the criteria has failed.
			if exists {
				return false
			}

			letters[letter] = 1
		}
	}

	return true
}
