// Package hamming provides hamming distance calculation.
package hamming

import "errors"

var (
	// ErrDifferentLengths indicates that the input strings
	// are not identical in their length.
	ErrDifferentLengths = errors.New("different length inputs")
)

// Distance calculates the hamming distance between two
// dna strands represented as strings.
func Distance(a, b string) (int, error) {

	if len(a) != len(b) {
		return 0, ErrDifferentLengths
	}

	var distance int = 0

	for i := range a {
		if a[i] != b[i] {
			distance++
		}
	}

	return distance, nil
}
