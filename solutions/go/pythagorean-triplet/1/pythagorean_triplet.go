package pythagorean

// Triplet represents a Pythagorean Triplet
type Triplet [3]int

// Sum tells us the total of the three values in the triplet
func (t Triplet) Sum() int {
	return t[0] + t[1] + t[2]
}

// Range finds all Pythagorean Triplets between min and max, inclusive.
func Range(min, max int) []Triplet {
	triplets := []Triplet{}

	for a := min; a <= max-2; a++ {
		for b := a + 1; b <= max-1; b++ {
			for c := a + 2; c <= max; c++ {
				if isTriplet(a, b, c) {
					triplets = append(triplets, Triplet{a, b, c})
				}
			}
		}
	}

	return triplets
}

// Sum finds all Pythagorean Triplets which meet the condition
// that a + b + c = p
func Sum(p int) []Triplet {
	triplets := []Triplet{}

	for _, triplet := range Range(1, p) {
		if triplet.Sum() == p {
			triplets = append(triplets, triplet)
		}
	}

	return triplets
}

// Dermine if a set of three numbers is a Pythagorean Triplet
func isTriplet(a, b, c int) bool {
	return ((a*a)+(b*b) == (c * c)) && a < b && b < c
}
