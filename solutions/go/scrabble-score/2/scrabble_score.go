package scrabble

import (
	"unicode"
)

// Score calculates the scrabble score for a given word
func Score(word string) int {
	score := 0

	for _, letter := range word {
		score += letterScore(unicode.ToUpper(letter))
	}

	return score
}

func letterScore(letter rune) int {
	switch letter {
	case 'A', 'E', 'I', 'L', 'N', 'O', 'R', 'S', 'T', 'U':
		return 1
	case 'D', 'G':
		return 2
	case 'B', 'C', 'M', 'P':
		return 3
	case 'F', 'H', 'V', 'W', 'Y':
		return 4
	case 'K':
		return 5
	case 'J', 'X':
		return 8
	case 'Q', 'Z':
		return 10
	default:
		return 0
	}
}
