package strain

// Ints represents a slice of ints
type Ints []int

// Keep all elements of a slice that evaluate as true
func (i Ints) Keep(f func(int) bool) Ints {
	var ints Ints
	for _, number := range i {
		if f(number) {
			ints = append(ints, number)
		}
	}
	return ints
}

// Discard removes all elements of a slice that evaluate as true
func (i Ints) Discard(f func(int) bool) Ints {
	var ints Ints

	for _, number := range i {
		if !f(number) {
			ints = append(ints, number)
		}
	}

	return ints
}

// Lists represents a slice of int slices
type Lists [][]int

// Keep all the list members that evaluate as true
func (l Lists) Keep(f func([]int) bool) Lists {
	var lists Lists

	for _, list := range l {
		if f(list) {
			lists = append(lists, list)
		}
	}

	return lists
}

// Strings represents a slice of strings
type Strings []string

// Keep all strings that evaluate as true
func (s Strings) Keep(f func(string) bool) Strings {
	var strings Strings

	for _, string := range s {
		if f(string) {
			strings = append(strings, string)
		}
	}

	return strings
}
