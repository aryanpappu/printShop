package pricing

import "fmt"

// PhotosPerPPSet is how many passport-size photos one "PP photo set" holds,
// the unit shops in Nepal price them by. A sheet of 16 is two sets.
// resources/js/lib/pricing.ts mirrors this (ppPhotoCost).
const PhotosPerPPSet = 8

// PPPhotoCost prices sheets of perSheet passport-size photos (8 or 16) at
// setPrice per set of eight.
func PPPhotoCost(setPrice, perSheet, sheets int64) (int64, error) {
	if setPrice < 0 || perSheet < PhotosPerPPSet || perSheet%PhotosPerPPSet != 0 || sheets < 1 {
		return 0, fmt.Errorf("pricing: %d photos on %d sheets isn't a PP photo order", perSheet, sheets)
	}

	sets, err := Mul(perSheet/PhotosPerPPSet, sheets)
	if err != nil {
		return 0, err
	}

	return Mul(sets, setPrice)
}
