package dna

import "errors"

// Histogram is a mapping from nucleotide to its count in given DNA.
type Histogram map[rune]int32

// DNA is a list of nucleotides.
type DNA string

// Counts generates a histogram of valid nucleotides in the given DNA.
// Returns an error if d contains an invalid nucleotide.
func (d DNA) Counts() (Histogram, error) {
	// Initialize an empty histogram
	h := Histogram{'A': 0, 'C': 0, 'G': 0, 'T': 0}

	// Traverse the DNA string and count the nucleotides
	for _, letter := range d {

		// Check to see if the rune exists in our histogram
		count, ok := h[letter]

		if ok == true {
			// Increment the count for this rune
			h[letter] = count + 1
		} else {
			// Return an "Invalid Nucleotide" error
			return h, errors.New("DNA contains invalid nucleotide")
		}
	}

	return h, nil
}
