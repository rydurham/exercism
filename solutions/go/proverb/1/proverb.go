// Package proverb genrates a proverb from user input
package proverb

import "fmt"

// Proverb converts an array of strings into a proverb
// formatted as an array of strings
func Proverb(rhyme []string) []string {
	if len(rhyme) == 0 {
		return []string{}
	}

	var proverb []string
	length := len(rhyme)

	for i := range rhyme {
		if i+1 < length {
			proverb = append(proverb, stanza(rhyme[i], rhyme[i+1]))
		}
	}

	return append(proverb, fmt.Sprintf("And all for the want of a %v.", rhyme[0]))
}

func stanza(first, second string) string {
	return fmt.Sprintf("For want of a %v the %v was lost.", first, second)
}
