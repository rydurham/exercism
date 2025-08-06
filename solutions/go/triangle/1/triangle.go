// Package triangle determines the nature of
// a triangle given the length of its sides.
package triangle

import (
	"math"
)

// Kind represents a type of triangle.
type Kind string

const (
	// NaT means not a triangle
	NaT = "not a triangle"
	// Equ means equilateral
	Equ = "equilateral"
	// Iso means isosceles
	Iso = "isoceles"
	// Sca means scalene
	Sca = "scalene"
)

// KindFromSides uses the lengths of a triangle's sides
// to determine the type of triangle being represented.
func KindFromSides(a, b, c float64) Kind {

	if lengthsAreInvalid(a, b, c) {
		return Kind(NaT)
	}

	if a == b && b == c {
		return Kind(Equ)
	}

	if a == b || a == c || b == c {
		return Kind(Iso)
	}

	return Kind(Sca)
}

func lengthsAreInvalid(a, b, c float64) bool {

	// Check for invalid numbers
	if math.IsNaN(a) || math.IsNaN(b) || math.IsNaN(c) {
		return true
	}

	// Check for infinity values
	if math.IsInf(a, 0) || math.IsInf(b, 0) || math.IsInf(c, 0) {
		return true
	}

	// Check for negative values
	if a <= 0 || b <= 0 || c <= 0 {
		return true
	}

	// Check for triangle inequality
	if a+b < c || a+c < b || b+c < a {
		return true
	}

	return false
}
