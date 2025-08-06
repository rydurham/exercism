package strand

var translations = map[string]string{
	"G": "C",
	"C": "G",
	"T": "A",
	"A": "U",
}

// ToRNA converts a string of DNA nucleotides into their RNA equivalents.
func ToRNA(dna string) string {

	// An empty DNA string will return an empty RNA string
	if len(dna) == 0 {
		return ""
	}

	// Initialize an empty RNA string
	rna := ""

	for _, r := range dna {

		// Check the lookup table for the RNA equivalent
		translated, ok := translations[string(r)]

		// If the RNA value was found, add it to our RNA string
		if ok == true {
			rna = rna + translated
		}
	}

	// Return the translated RNA string
	return rna
}
