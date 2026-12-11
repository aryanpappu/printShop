// Package pageranges reads the pages a customer wants printed from a file,
// such as "1-5, 8". resources/js/lib/pageRanges.ts mirrors it so the order
// page can check a range and show its price before the order is sent; the
// server always checks it again against the file's page count.
package pageranges

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// MaxLength is the longest range a customer may type (order_items.page_range
// holds 200 characters).
const MaxLength = 200

// MaxParts is how many comma-separated parts a range may have.
const MaxParts = 50

// Selection is a checked page range.
type Selection struct {
	// Text is the range written the same way every time ("1-5, 8"), or ""
	// when every page prints.
	Text string
	// Pages is how many pages print.
	Pages int64
}

// All reports whether every page of the file prints.
func (s Selection) All() bool { return s.Text == "" }

// Error explains why a range can't be used, in words for the customer.
type Error struct{ Message string }

func (e *Error) Error() string { return e.Message }

func invalid(format string, args ...any) error {
	return &Error{Message: fmt.Sprintf(format, args...)}
}

type span struct{ from, to int64 }

// Parse checks input against a file of total pages. An empty input or "all"
// selects every page. Parts are page numbers or ranges ("3-7"); "10-" runs
// to the last page and "-4" starts at the first. Overlapping parts count each
// page once, and the result lists the pages in order.
func Parse(input string, total int64) (Selection, error) {
	if total < 1 {
		return Selection{}, invalid("This file has no pages to print.")
	}

	text := strings.TrimSpace(input)
	if text == "" || strings.EqualFold(text, "all") {
		return Selection{Pages: total}, nil
	}
	if len(text) > MaxLength {
		return Selection{}, invalid("That page range is too long. Use ranges such as 1-5, 8.")
	}

	// Phones type en and em dashes for "-".
	text = strings.NewReplacer("–", "-", "—", "-", "‒", "-", "−", "-").Replace(text)
	parts := strings.FieldsFunc(text, func(r rune) bool { return r == ',' || r == ';' })
	if len(parts) == 0 {
		return Selection{}, invalid("Enter pages such as 1-5, 8, or leave it empty for all pages.")
	}
	if len(parts) > MaxParts {
		return Selection{}, invalid("Use at most %d parts in a page range.", MaxParts)
	}

	spans := make([]span, 0, len(parts))
	for _, part := range parts {
		s, err := parsePart(strings.TrimSpace(part), total)
		if err != nil {
			return Selection{}, err
		}
		spans = append(spans, s)
	}

	merged := merge(spans)
	pages := int64(0)
	for _, s := range merged {
		pages += s.to - s.from + 1
	}
	if pages == total {
		return Selection{Pages: total}, nil
	}

	return Selection{Text: format(merged), Pages: pages}, nil
}

func parsePart(part string, total int64) (span, error) {
	if part == "" {
		return span{}, invalid("Enter pages such as 1-5, 8, or leave it empty for all pages.")
	}

	from, to, isRange := strings.Cut(part, "-")
	if !isRange {
		page, err := number(part, total)
		if err != nil {
			return span{}, err
		}

		return span{page, page}, nil
	}
	if strings.Contains(to, "-") {
		return span{}, invalid("%q isn't a page range. Write ranges such as 2-5.", part)
	}

	start, end := int64(1), total
	var err error
	if strings.TrimSpace(from) != "" {
		if start, err = number(from, total); err != nil {
			return span{}, err
		}
	}
	if strings.TrimSpace(to) != "" {
		if end, err = number(to, total); err != nil {
			return span{}, err
		}
	}
	if strings.TrimSpace(from) == "" && strings.TrimSpace(to) == "" {
		return span{}, invalid("%q isn't a page range. Write ranges such as 2-5.", part)
	}
	if start > end {
		return span{}, invalid("Write %s with the lower page first, such as %d-%d.", part, end, start)
	}

	return span{start, end}, nil
}

func number(raw string, total int64) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.TrimLeft(raw, "0123456789") != "" || len(raw) > 6 {
		return 0, invalid("%q isn't a page number. Use ranges such as 1-5, 8.", raw)
	}
	page, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0, invalid("%q isn't a page number. Use ranges such as 1-5, 8.", raw)
	}
	if page < 1 {
		return 0, invalid("Page numbers start at 1.")
	}
	if page > total {
		if total == 1 {
			return 0, invalid("This file has only 1 page.")
		}

		return 0, invalid("This file has only %d pages, so there's no page %d.", total, page)
	}

	return page, nil
}

func merge(spans []span) []span {
	slices.SortFunc(spans, func(a, b span) int {
		if a.from != b.from {
			return int(a.from - b.from)
		}

		return int(a.to - b.to)
	})

	merged := []span{}
	for _, s := range spans {
		if n := len(merged); n > 0 && s.from <= merged[n-1].to+1 {
			merged[n-1].to = max(merged[n-1].to, s.to)
			continue
		}
		merged = append(merged, s)
	}

	return merged
}

func format(spans []span) string {
	parts := make([]string, len(spans))
	for i, s := range spans {
		if s.from == s.to {
			parts[i] = strconv.FormatInt(s.from, 10)
		} else {
			parts[i] = strconv.FormatInt(s.from, 10) + "-" + strconv.FormatInt(s.to, 10)
		}
	}

	return strings.Join(parts, ", ")
}
