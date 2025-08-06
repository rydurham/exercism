// Package leap determines if a given year is a leap year.
package leap

// IsLeapYear returns true if the provided year is a leap year
// according to the Gregorian calendar.
func IsLeapYear(year int) bool {

	if year%4 != 0 {
		return false
	}

	if year%100 == 0 && year%400 != 0 {
		return false
	}

	return true
}
