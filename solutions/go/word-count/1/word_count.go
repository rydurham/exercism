package wordcount

import (
	"regexp"
	"strings"
)

// Frequency is a map that represents a word count for a string.
type Frequency map[string]int

// WordCount counts all of the words in a string.
func WordCount(input string) Frequency {
	freq := make(Frequency)

	// Remove punctuation
	regex, err := regexp.Compile("[!&@,$%^:.]+")
	if err != nil {
		panic(err)
	}
	input = regex.ReplaceAllString(input, " ")

	// Remove single quotes that are adjacent to whitespace
	regex, err = regexp.Compile("( '|' )+")
	if err != nil {
		panic(err)
	}
	input = regex.ReplaceAllString(input, " ")

	// Remove quotes from the front and back of the string
	regex, err = regexp.Compile("(['\"]$|^['\"])")
	if err != nil {
		panic(err)
	}
	input = regex.ReplaceAllString(input, " ")

	// Split string on whitespace and count the words
	for _, word := range strings.Fields(input) {
		word = strings.ToLower(word)
		count, exists := freq[word]
		if !exists {
			freq[word] = 0
			count = 0
		}
		freq[word] = count + 1
	}

	return freq
}
