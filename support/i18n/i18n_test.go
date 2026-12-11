package i18n

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestParseAcceptsOnlyEnglishAndNepali(t *testing.T) {
	for value, want := range map[string]Locale{"en": English, "ne": Nepali, " NE ": Nepali, "En": English} {
		if got, ok := Parse(value); !ok || got != want {
			t.Errorf("Parse(%q) = %q, %v; want %q", value, got, ok, want)
		}
	}
	for _, value := range []string{"", "np", "fr", "nepali", "en-US"} {
		if got, ok := Parse(value); ok {
			t.Errorf("Parse(%q) = %q, want no locale", value, got)
		}
	}
}

func TestCustomerPagesDefaultToNepali(t *testing.T) {
	for _, path := range []string{"/", "", "/signup", "/offline", "/s/kathmandu-prints", "/s/x/orders", "/orders/ABC123", "/orders/ABC123/receipt", "/payments/esewa/success"} {
		if got := Default(path); got != Nepali {
			t.Errorf("Default(%q) = %q, want ne", path, got)
		}
	}
	for _, path := range []string{"/login", "/staff", "/staff/orders/1", "/admin/shops", "/api/shops/x/uploads", "/signups", "/ordersx"} {
		if got := Default(path); got != English {
			t.Errorf("Default(%q) = %q, want en", path, got)
		}
	}
}

func TestTranslateUsesTheCatalogue(t *testing.T) {
	english := "Add at least one file to print."
	if got := Translate(English, english); got != english {
		t.Errorf("English changed: %q", got)
	}
	if got := Translate(Nepali, english); got != "प्रिन्ट गर्न कम्तीमा एउटा फाइल थप्नुहोस्।" {
		t.Errorf("Nepali = %q", got)
	}
	// Messages the catalogue doesn't know stay in English.
	if got := Translate(Nepali, "Something new."); got != "Something new." {
		t.Errorf("unknown message = %q", got)
	}
}

func TestTranslateFillsPatterns(t *testing.T) {
	if got := Translate(Nepali, "Order K7Q2 updated."); got != "अर्डर K7Q2 अपडेट भयो।" {
		t.Errorf("toast = %q", got)
	}
	// {attribute} goes through the field names.
	if got := Translate(Nepali, "The name field is required."); got != "नाम चाहिन्छ।" {
		t.Errorf("required = %q", got)
	}
	// A field the catalogue doesn't name keeps its English name.
	if got := Translate(Nepali, "The widget field is required."); got != "widget चाहिन्छ।" {
		t.Errorf("unknown field = %q", got)
	}
}

func TestEveryNepaliEntryKeepsItsPlaceholders(t *testing.T) {
	for english, text := range nepaliPatterns {
		for _, name := range placeholder.FindAllString(english, -1) {
			if !strings.Contains(text, name) {
				t.Errorf("%q: the Nepali %q lacks %s", english, text, name)
			}
		}
	}
	for english, text := range nepali {
		if strings.TrimSpace(text) == "" {
			t.Errorf("%q has no Nepali", english)
		}
		if placeholder.MatchString(english) {
			t.Errorf("%q has a placeholder; move it to nepaliPatterns", english)
		}
	}
}

// TestCatalogueMessagesAreStillSent checks that every English message in
// the catalogue still appears in the app's Go code, so a reworded message
// doesn't silently lose its Nepali. Patterns are checked by their longest
// fixed part.
func TestCatalogueMessagesAreStillSent(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	var source strings.Builder
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case "node_modules", "vendor", ".git", "i18n", "public", "storage", "e2e":
				return filepath.SkipDir
			}

			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		source.Write(content)

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	code := source.String()

	for _, english := range Entries() {
		if fragments, ok := assembled[english]; ok {
			checkFragments(t, code, english, fragments)

			continue
		}
		if !strings.Contains(code, english) && !strings.Contains(code, strings.ReplaceAll(english, `"`, `\"`)) {
			t.Errorf("no Go code sends %q any more; update or remove its entry in nepali.go", english)
		}
	}
	for _, english := range Patterns() {
		if framework(english) {
			continue
		}
		if fragments, ok := assembled[english]; ok {
			checkFragments(t, code, english, fragments)

			continue
		}
		part := longestFixedPart(english)
		if !strings.Contains(code, part) {
			t.Errorf("no Go code sends %q any more (looked for %q); update or remove its entry in nepali.go", english, part)
		}
	}
}

// assembled lists the messages that the code builds from parts (or that the
// framework sends), with the parts to look for. An empty list means the
// framework's own message.
var assembled = map[string][]string{
	"The password is incorrect.":     {}, // the current_password rule
	"{name} is now an owner.":        {`" is now "`, `"an owner"`},
	"{name} is now staff.":           {`" is now "`, `"staff"`},
	"{name} is paused.":              {`" is "`, `"paused"`},
	"{name} is taking orders again.": {`" is "`, `"taking orders again"`},
}

func checkFragments(t *testing.T, code, english string, fragments []string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(code, fragment) {
			t.Errorf("no Go code builds %q any more (looked for %s); update or remove its entry in nepali.go", english, fragment)
		}
	}
}

// framework reports whether a pattern is one of the framework's own
// validation messages, which aren't in the app's code.
func framework(english string) bool {
	return strings.Contains(english, "{attribute}")
}

func longestFixedPart(english string) string {
	longest := ""
	for _, part := range regexp.MustCompile(`\{[a-z_]+\}`).Split(english, -1) {
		part = strings.TrimSpace(part)
		if len(part) > len(longest) {
			longest = part
		}
	}

	return longest
}
