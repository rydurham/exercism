package etl

import "strings"

// Transform the scrabble score data format from being
// ordered by point level to being ordered by letter
func Transform(input map[int][]string) map[string]int {
	output := make(map[string]int)

	for points, group := range input {

		for _, letter := range group {
			lowercase := strings.ToLower(letter)
			output[lowercase] = points
		}

	}

	return output
}
