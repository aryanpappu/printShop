// Package notifications holds the messages Chhapo sends to customers.
package notifications

import (
	"fmt"
	"strings"

	"go.laravel.com/notification"
	"go.laravel.com/sms"
)

// OrderReady tells a customer that their print order is waiting at the
// counter. It goes to an on-demand SMS route, because customers don't have
// accounts.
type OrderReady struct {
	Code     string
	ShopName string
	// Locale is the language the order was placed in: "ne" texts in
	// Nepali, anything else in English.
	Locale string
}

// Messages sends the text through Sparrow when the route names it, and
// through the framework's SMS sender (Telnyx, or the log) otherwise.
func (n OrderReady) Messages(routes notification.Routes) (notification.Messages, error) {
	if _, ok := routes["sparrow"]; ok {
		return notification.Messages{Channels: []any{SparrowText{Body: n.Text()}}}, nil
	}

	return notification.Messages{
		Channels: []any{sms.Text{Body: n.Text()}},
	}, nil
}

// SMSRoutes addresses a text to number through the configured sender:
// SMS_SENDER=sparrow goes to the Sparrow channel, anything else to the
// framework's "sms" channel.
func SMSRoutes(sender, number string) notification.Routes {
	if sender == "sparrow" {
		return notification.Routes{"sparrow": number}
	}

	return notification.Routes{"sms": number}
}

// IsNepaliNumber reports whether an E.164 number from [SMSNumber] is in
// Nepal. Texts abroad cost the shop far more, and are a way to run up its
// bill (SMS pumping), so they need SMS_ALLOW_INTERNATIONAL=true.
func IsNepaliNumber(number string) bool {
	return strings.HasPrefix(number, "+977")
}

// Text is the SMS body, kept short so it fits in one message (a Nepali
// text is sent as Unicode, which fits 70 characters in one message rather
// than 160, so it may take two).
func (n OrderReady) Text() string {
	if n.Locale == "ne" {
		return fmt.Sprintf("Chhapo: %s मा तपाईंको अर्डर %s तयार छ। लिन आउनुहोस्।", n.ShopName, n.Code)
	}

	return fmt.Sprintf("Chhapo: your order %s at %s is ready to collect.", n.Code, n.ShopName)
}

// SMSNumber turns the phone number a customer typed on the order form into
// E.164 form. Customers in Nepal usually type a 10-digit mobile number such as
// 9800000000, so that gets Nepal's +977 prefix. It reports false for anything
// that can't receive a text, such as a landline or a typo.
func SMSNumber(typed string) (string, bool) {
	digits := strings.Map(func(r rune) rune {
		if strings.ContainsRune(" -.()", r) {
			return -1
		}

		return r
	}, strings.TrimSpace(typed))

	switch {
	case digits == "":
		return "", false
	case strings.HasPrefix(digits, "+"):
	case strings.HasPrefix(digits, "00"):
		digits = "+" + digits[2:]
	case len(digits) == 13 && strings.HasPrefix(digits, "9779"):
		digits = "+" + digits
	case len(digits) == 10 && strings.HasPrefix(digits, "9"):
		digits = "+977" + digits
	default:
		return "", false
	}

	number, err := sms.Normalize(digits)
	if err != nil {
		return "", false
	}

	return number, true
}
