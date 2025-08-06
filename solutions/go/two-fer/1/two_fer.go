// Packate twofer allows me to share with someone else.
package twofer

// ShareWith returns a concatenated string indicating
// who I am sharing with and how we are sharing.
func ShareWith(name string) string {

	if len(name) == 0 {
		name = "you"
	}

	return "One for " + name + ", one for me."
}
