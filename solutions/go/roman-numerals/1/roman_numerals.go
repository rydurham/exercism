package romannumerals

import (
	"errors"
)

// ToRomanNumeral converts an integer into its
// roman numeral equivalent (string)
func ToRomanNumeral(arabic int) (string, error) {

	var roman string

	if arabic < 1 {
		return "", errors.New("too low")
	}

	if arabic > 3000 {
		return "", errors.New("too high")
	}

	for {
		if arabic < 1 {
			break
		}

		nextLetter(&arabic, &roman)
	}

	return roman, nil
}

var lookup = map[int]string{
	1000: "M",
	900:  "CM",
	500:  "D",
	400:  "CD",
	100:  "C",
	90:   "XC",
	50:   "L",
	40:   "XL",
	10:   "X",
	9:    "IX",
	5:    "V",
	4:    "IV",
	1:    "I",
}

var lookupOrder = []int{1000, 900, 500, 400, 100, 90, 50, 40, 10, 9, 5, 4, 1}

func nextLetter(arabic *int, roman *string) {

	for _, level := range lookupOrder {
		if level <= *arabic {
			*arabic -= level
			*roman += lookup[level]
			return
		}
	}

}
