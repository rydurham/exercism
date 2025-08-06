package protein

import (
	"errors"
)

var (
	// ErrStop indicates that we have reached the end of the input string
	ErrStop = errors.New("end of input string")
	// ErrInvalidBase indicates an invalid base
	ErrInvalidBase = errors.New("invalid base")
)

// FromRNA converts a string of RNA codons into their protein equivalents.
func FromRNA(rna string) ([]string, error) {
	proteins := []string{}

	for i := 0; i < len(rna); i = i + 3 {

		// Ensure we have not reached the end
		// of the RNA string prematurely
		if i+3 > len(rna) {
			return proteins, ErrInvalidBase
		}

		// Extract the current codon from
		// the RNA string
		codon := rna[i : i+3]

		// Translate the codon into its
		// protein equivalent
		protein, err := FromCodon(codon)

		// If this is a "STOP" codon we
		// will halt futher evaluation
		if err == ErrStop {
			break
		}

		// If a different error occurred
		// we will skip this codon
		if err != nil {
			continue
		}

		// Add this protein to our return slice
		proteins = append(proteins, protein)
	}

	return proteins, nil
}

// FromCodon translates a codon string into its protein equivalent
func FromCodon(codon string) (string, error) {
	switch codon {
	case "AUG":
		return "Methionine", nil
	case "UUU", "UUC":
		return "Phenylalanine", nil
	case "UUA", "UUG":
		return "Leucine", nil
	case "UCU", "UCC", "UCA", "UCG":
		return "Serine", nil
	case "UAU", "UAC":
		return "Tyrosine", nil
	case "UGU", "UGC":
		return "Cysteine", nil
	case "UGG":
		return "Tryptophan", nil
	case "UAA", "UAG", "UGA":
		return "", ErrStop
	default:
		return "", ErrInvalidBase
	}
}
