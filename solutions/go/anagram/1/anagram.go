package anagram

import (
	"strings"
	"unicode"
)

// Detect an anagram of an input string from
// a list of candidate strings
func Detect(subject string, candidates []string) []string {
	letterMap := freq(subject)
	anagrams := []string{}

	for _, candidate := range candidates {

		// words cannot be anagrams of themselves
		if strings.ToLower(subject) == strings.ToLower(candidate) {
			continue
		}

		// Compare the candidate to the subject
		candidateMap := freq(candidate)
		if hasSameLetterCount(letterMap, candidateMap) {
			anagrams = append(anagrams, candidate)
		}
	}

	return anagrams
}

// Determine a letter count for a string
func freq(input string) map[rune]int {
	letterMap := make(map[rune]int)

	for _, r := range input {
		key := unicode.ToLower(r)
		if unicode.IsLetter(key) {
			count, exists := letterMap[key]

			if !exists {
				letterMap[key] = 0
				count = 0
			}

			letterMap[key] = count + 1
		}
	}

	return letterMap
}

// Determine if two letter maps are identical.
func hasSameLetterCount(a map[rune]int, b map[rune]int) bool {

	if len(a) != len(b) {
		return false
	}

	for r, c := range a {
		count, exists := b[r]
		if !exists || c != count {
			return false
		}
	}
	return true
}
