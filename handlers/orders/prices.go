package orders

import "app/support/pricing"

type PagePrice struct {
	PaperSize    pricing.PaperSize `json:"paper_size"`
	ColorMode    pricing.ColorMode `json:"color_mode"`
	Sides        pricing.Sides     `json:"sides"`
	PricePerPage int64             `json:"price_per_page"`
}

type BindingPrice struct {
	Binding pricing.Binding `json:"binding"`
	Price   int64           `json:"price"`
}

type Prices struct {
	Pages           []PagePrice    `json:"pages"`
	Bindings        []BindingPrice `json:"bindings"`
	CollageSheetFee int64          `json:"collage_sheet_fee"`
}

// PriceList lays out a shop's rates in a fixed order for the pages.
func PriceList(rates pricing.Rates) Prices {
	list := Prices{CollageSheetFee: rates.CollageSheetFee, Pages: []PagePrice{}, Bindings: []BindingPrice{}}

	for _, size := range pricing.PaperSizes {
		for _, color := range pricing.ColorModes {
			for _, sides := range pricing.AllSides {
				price, ok := rates.PerPage[pricing.RateKey{Size: size, Color: color, Sides: sides}]
				if !ok {
					continue
				}
				list.Pages = append(list.Pages, PagePrice{PaperSize: size, ColorMode: color, Sides: sides, PricePerPage: price})
			}
		}
	}

	for _, binding := range pricing.Bindings {
		if price, ok := rates.Binding[binding]; ok {
			list.Bindings = append(list.Bindings, BindingPrice{Binding: binding, Price: price})
		}
	}

	return list
}
