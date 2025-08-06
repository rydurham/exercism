package encode

import (
	"strconv"
	"unicode"
)

// RunLengthEncode performs run length encoding on a string
func RunLengthEncode(input string) string {
	var previous byte
	previousCount := 0
	encoded := ""

	// Have we been given an empty string?
	if len(input) == 0 {
		return ""
	}

	for i := 0; i < len(input)+1; i++ {

		// Have we just started?
		if previous == 0 {
			previous = input[i]
			previousCount = 1
			continue
		}

		// Are we at the end of the input string?
		if i == len(input) {
			if previousCount > 1 {
				encoded = encoded + strconv.Itoa(previousCount)
			}
			encoded = encoded + string(previous)
			break
		}

		// Compare the current index byte to the previous byte
		if input[i] != previous {
			if previousCount > 1 {
				encoded = encoded + strconv.Itoa(previousCount)
			}
			encoded = encoded + string(previous)

			// Queue up the next comparisson
			previous = input[i]
			previousCount = 1
		} else {
			previousCount++
		}

	}
	return encoded
}

// RunLengthDecode converts a string from run length encoding back to the original string
func RunLengthDecode(input string) string {

	// Have we been given an empty string?
	if len(input) == 0 {
		return ""
	}

	letterCount := []rune{}
	decoded := ""

	// Decode the input string
	for _, r := range input {
		// If this rune is a number, add it to our number slice
		if unicode.IsNumber(r) {
			letterCount = append(letterCount, r)
			continue
		}

		// If this rune is not a number, and we don't have a letter count on deck,
		// we can assume this is a single letter.
		if !unicode.IsNumber(r) && len(letterCount) == 0 {
			decoded += string(r)
			continue
		}

		// If the rune is not a number and we have letter count on hand,
		// append this rune to the decode string that many times.
		if !unicode.IsNumber(r) {
			count, err := strconv.Atoi(string(letterCount))
			if err != nil {
				panic(err)
			}

			for i := 0; i < count; i++ {
				decoded += string(r)
			}

			// Once we have used a letter count we need
			// to reset the accumulator slice.
			letterCount = []rune{}
		}
	}

	return decoded
}
