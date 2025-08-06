package pangram

import (
	"unicode"
)

// IsPangram tells us whether an input string uses
// all of the letters in the english alphabet.
func IsPangram(input string) bool {

	if len(input) == 0 {
		return false
	}

	letterMap := make(map[rune]bool)
	for _, r := range input {
		key := unicode.ToLower(r)
		if unicode.IsLetter(key) {
			letterMap[key] = true
		}
	}

	return len(letterMap) == 26
}
