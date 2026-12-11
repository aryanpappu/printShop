// Package pricing works out what a print order costs. Every amount is in
// paisa (1 NPR = 100 paisa) so totals never pick up rounding errors.
package pricing

import (
	"errors"
	"fmt"
)

type PaperSize string

const (
	A4    PaperSize = "A4"
	A3    PaperSize = "A3"
	Legal PaperSize = "LEGAL"
)

var PaperSizes = []PaperSize{A4, A3, Legal}

type ColorMode string

const (
	BlackAndWhite ColorMode = "BW"
	FullColor     ColorMode = "COLOR"
)

var ColorModes = []ColorMode{BlackAndWhite, FullColor}

type Sides string

const (
	SingleSided Sides = "SINGLE"
	DoubleSided Sides = "DOUBLE"
)

var AllSides = []Sides{SingleSided, DoubleSided}

type Binding string

const (
	NoBinding     Binding = "NONE"
	Staple        Binding = "STAPLE"
	SpiralBinding Binding = "SPIRAL"
	HardBinding   Binding = "HARD"
)

var Bindings = []Binding{NoBinding, Staple, SpiralBinding, HardBinding}

// PhotosPerCollageSheet is how many photos fit on one collage sheet...
const PhotosPerCollageSheet = 12

type RateKey struct {
	Size  PaperSize
	Color ColorMode
	Sides Sides
}

// Rates is one shop's price list.
type Rates struct {
	PerPage         map[RateKey]int64
	Binding         map[Binding]int64
	CollageSheetFee int64
	// Discounts are the shop's bulk and student discounts (see Discounts).
	Discounts Discounts
}

type Item struct {
	Pages   int64
	Copies  int64
	Color   ColorMode
	Sides   Sides
	Binding Binding
}

// ErrNoRate means the shop has no price for an option, so it doesn't offer it.
var ErrNoRate = errors.New("pricing: the shop doesn't offer this option")

// ItemCost charges every printed page at the rate for its size, colour and
// sides, plus one binding per copy.
func (r Rates) ItemCost(size PaperSize, item Item) (int64, error) {
	if item.Pages < 1 || item.Copies < 1 {
		return 0, fmt.Errorf("pricing: an item needs at least one page and one copy")
	}

	rate, ok := r.PerPage[RateKey{Size: size, Color: item.Color, Sides: item.Sides}]
	if !ok {
		return 0, fmt.Errorf("%w: %s %s %s", ErrNoRate, size, item.Color, item.Sides)
	}

	binding := int64(0)
	if item.Binding != "" && item.Binding != NoBinding {
		price, ok := r.Binding[item.Binding]
		if !ok {
			return 0, fmt.Errorf("%w: %s binding", ErrNoRate, item.Binding)
		}
		binding = price
	}

	pages, err := Mul(item.Pages, item.Copies)
	if err != nil {
		return 0, err
	}
	printing, err := Mul(pages, rate)
	if err != nil {
		return 0, err
	}
	bindings, err := Mul(binding, item.Copies)
	if err != nil {
		return 0, err
	}

	return Add(printing, bindings)
}

// CollageSheets is the number of sheets needed to print the photos.
func CollageSheets(photos int) int64 {
	if photos <= 0 {
		return 0
	}

	return int64((photos + PhotosPerCollageSheet - 1) / PhotosPerCollageSheet)
}

// CollageCost prints each collage sheet single-sided in full colour, plus the
// shop's layout fee per sheet.
func (r Rates) CollageCost(size PaperSize, photos int) (sheets int64, cost int64, err error) {
	sheets = CollageSheets(photos)
	if sheets == 0 {
		return 0, 0, nil
	}

	rate, ok := r.PerPage[RateKey{Size: size, Color: FullColor, Sides: SingleSided}]
	if !ok {
		return 0, 0, fmt.Errorf("%w: %s colour photo sheet", ErrNoRate, size)
	}

	perSheet, err := Add(rate, r.CollageSheetFee)
	if err != nil {
		return 0, 0, err
	}
	cost, err = Mul(sheets, perSheet)
	if err != nil {
		return 0, 0, err
	}

	return sheets, cost, nil
}

// Defaults is a starting price list for a new shop in Kathmandu, in paisa.
func Defaults() Rates {
	return Rates{
		PerPage: map[RateKey]int64{
			{A4, BlackAndWhite, SingleSided}:    200,
			{A4, BlackAndWhite, DoubleSided}:    150,
			{A4, FullColor, SingleSided}:        1000,
			{A4, FullColor, DoubleSided}:        800,
			{A3, BlackAndWhite, SingleSided}:    500,
			{A3, BlackAndWhite, DoubleSided}:    400,
			{A3, FullColor, SingleSided}:        2500,
			{A3, FullColor, DoubleSided}:        2000,
			{Legal, BlackAndWhite, SingleSided}: 300,
			{Legal, BlackAndWhite, DoubleSided}: 250,
			{Legal, FullColor, SingleSided}:     1200,
			{Legal, FullColor, DoubleSided}:     1000,
		},
		Binding: map[Binding]int64{
			Staple:        500,
			SpiralBinding: 4000,
			HardBinding:   15000,
		},
		CollageSheetFee: 2000,
	}
}
