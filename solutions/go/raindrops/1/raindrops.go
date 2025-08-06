package raindrops

import (
	"strconv"
)

// Convert a number into a string representing the sounds of raindrops.
// Rules:
// 	 - If the number has a factor of 3, include the "Pling" sound
// 	 - If the number has a factor of 5, include the "Plang" sound
// 	 - If the number has a factor of 7, include the "Plong" sound
//   - If the number has none of these factors, return the
//     number itself as a string
func Convert(drops int) string {

	raindrops := ""

	if hasFactor(drops, 3) {
		raindrops = raindrops + "Pling"
	}

	if hasFactor(drops, 5) {
		raindrops = raindrops + "Plang"
	}

	if hasFactor(drops, 7) {
		raindrops = raindrops + "Plong"
	}

	if len(raindrops) > 0 {
		return raindrops
	}

	return strconv.Itoa(drops)
}

// Can a certain number be factored evenly by another number?
func hasFactor(number, factor int) bool {
	return number%factor == 0
}
