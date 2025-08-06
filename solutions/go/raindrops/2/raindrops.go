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

	if drops%3 == 0 {
		raindrops += "Pling"
	}

	if drops%5 == 0 {
		raindrops += "Plang"
	}

	if drops%7 == 0 {
		raindrops += "Plong"
	}

	if len(raindrops) > 0 {
		return raindrops
	}

	return strconv.Itoa(drops)
}
