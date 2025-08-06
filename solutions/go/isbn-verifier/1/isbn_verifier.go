package isbn

import (
	"unicode"
)

// ISBN represents an ISBN number as a slice of ints
type ISBN []int

func (i ISBN) product() int {
	return i[0]*10 + i[1]*9 + i[2]*8 + i[3]*7 + i[4]*6 + i[5]*5 + i[6]*4 + i[7]*3 + i[8]*2 + i[9]*1
}

func (i ISBN) isValid() bool {
	return (i.product())%11 == 0
}

// IsValidISBN determines if a string contains a valid ISBN-10 number.
func IsValidISBN(isbnStr string) bool {

	if len(isbnStr) == 0 {
		return false
	}

	isbn := parseIsbnString(isbnStr)

	if len(isbn) < 10 || len(isbn) > 10 {
		return false
	}

	return isbn.isValid()
}

// Convert a string representing an ISBN number to an ISBN slice.
func parseIsbnString(isbnStr string) ISBN {
	isbn := ISBN{}

	for index, char := range isbnStr {

		if char == 'X' && index == len(isbnStr)-1 {
			isbn = append(isbn, 10)
			continue
		}

		if !unicode.IsNumber(char) {
			continue
		}

		isbn = append(isbn, int(char-'0'))
	}

	return isbn
}
