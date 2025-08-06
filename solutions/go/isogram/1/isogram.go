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
			count, exists := letters[letter]
			if !exists {
				count = 0
			}
			letters[letter] = count + 1
		}
	}

	// Check to see if any letter has
	// been counted more than once
	for _, count := range letters {
		if count > 1 {
			return false
		}
	}

	return true
}
