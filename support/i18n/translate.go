package i18n

import (
	"regexp"
	"sort"
	"strings"
)

// Translate returns english in locale: the catalogue's Nepali for it, or
// english itself when locale is English or the catalogue has no entry.
//
// An entry may hold placeholders such as {name} for the parts of a message
// that change (a name, a number). They match any text and are copied into
// the Nepali; {attribute} is also translated through the field names.
func Translate(locale Locale, english string) string {
	if locale != Nepali || english == "" {
		return english
	}
	if text, ok := nepali[english]; ok {
		return text
	}
	for _, p := range patterns {
		match := p.re.FindStringSubmatch(english)
		if match == nil {
			continue
		}
		text := p.nepali
		for i, name := range p.names {
			value := match[i+1]
			if name == "attribute" {
				value = attribute(value)
			}
			text = strings.ReplaceAll(text, "{"+name+"}", value)
		}

		return text
	}

	return english
}

// attribute translates a field name in a framework message, such as "name".
func attribute(name string) string {
	if text, ok := attributes[strings.ToLower(name)]; ok {
		return text
	}

	return name
}

type pattern struct {
	re     *regexp.Regexp
	names  []string
	nepali string
}

var (
	placeholder = regexp.MustCompile(`\{([a-z_]+)\}`)
	patterns    = compile(nepaliPatterns)
)

// compile turns each English pattern into an anchored regular expression,
// longest first, so a more specific pattern wins.
func compile(entries map[string]string) []pattern {
	keys := make([]string, 0, len(entries))
	for english := range entries {
		keys = append(keys, english)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) > len(keys[j])
		}

		return keys[i] < keys[j]
	})

	compiled := make([]pattern, 0, len(keys))
	for _, english := range keys {
		var names []string
		var expr strings.Builder
		expr.WriteString("^")
		last := 0
		for _, loc := range placeholder.FindAllStringSubmatchIndex(english, -1) {
			expr.WriteString(regexp.QuoteMeta(english[last:loc[0]]))
			expr.WriteString("(.+?)")
			names = append(names, english[loc[2]:loc[3]])
			last = loc[1]
		}
		expr.WriteString(regexp.QuoteMeta(english[last:]))
		expr.WriteString("$")
		compiled = append(compiled, pattern{re: regexp.MustCompile(expr.String()), names: names, nepali: entries[english]})
	}

	return compiled
}

// Entries returns the English messages of the catalogue (without patterns),
// for tests that check each one is still sent somewhere.
func Entries() []string {
	keys := make([]string, 0, len(nepali))
	for english := range nepali {
		keys = append(keys, english)
	}
	sort.Strings(keys)

	return keys
}

// Patterns returns the catalogue's English patterns, such as
// "Order {code} updated.".
func Patterns() []string {
	keys := make([]string, 0, len(nepaliPatterns))
	for english := range nepaliPatterns {
		keys = append(keys, english)
	}
	sort.Strings(keys)

	return keys
}
