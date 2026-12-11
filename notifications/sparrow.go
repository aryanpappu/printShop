package notifications

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"go.laravel.com/httpclient"
	"go.laravel.com/notification"

	"app/services"
)

// Sparrow SMS (sparrowsms.com) is a Nepali gateway that delivers to NTC and
// Ncell mobiles for far less than an international provider. Choose it with
// SMS_SENDER=sparrow, SPARROW_TOKEN and SPARROW_FROM.
//
// The framework's sms package only knows Telnyx, so Sparrow is a
// notification channel of its own: notifications put a SparrowText beside
// (in place of) an sms.Text when the route is "sparrow".

// SparrowText is one text message sent through Sparrow SMS.
type SparrowText struct {
	Body string `json:"body"`
}

// Validate keeps a message within what Sparrow accepts.
func (t SparrowText) Validate() error {
	if strings.TrimSpace(t.Body) == "" {
		return errors.New("sparrow: the message is empty")
	}
	if len([]rune(t.Body)) > 1600 {
		return errors.New("sparrow: the message is longer than 1,600 characters")
	}

	return nil
}

// SparrowNotifiable receives texts through Sparrow at a Nepali mobile number.
type SparrowNotifiable interface {
	SparrowNumber() string
}

// SparrowChannel sends SparrowText messages. Register it in bootstrap/app.go.
var SparrowChannel = notification.NewChannel("sparrow", SparrowNotifiable.SparrowNumber, sendSparrow)

// SparrowRejectedError is Sparrow refusing a message for good, such as a bad
// token or a number it can't reach, so the queue doesn't retry it.
type SparrowRejectedError struct {
	Code    int
	Message string
}

func (e *SparrowRejectedError) Error() string {
	return fmt.Sprintf("sparrow: message refused (%d): %s", e.Code, e.Message)
}

func (e *SparrowRejectedError) Permanent() bool { return true }

type sparrowReply struct {
	ResponseCode int    `json:"response_code"`
	Response     string `json:"response"`
	Count        int    `json:"count"`
}

// sendSparrow posts one message to Sparrow's v2 API
// (POST https://api.sparrowsms.com/v2/sms/ with token, from, to and text).
// Sparrow takes the 10-digit local number, without +977.
func sendSparrow(ctx context.Context, number string, text SparrowText) error {
	settings := services.From(ctx).SMS.Sparrow
	if settings.Token == "" || settings.From == "" {
		return &SparrowRejectedError{Code: 0, Message: "SPARROW_TOKEN and SPARROW_FROM must be set"}
	}

	local, ok := strings.CutPrefix(number, "+977")
	if !ok || len(local) != 10 {
		return &SparrowRejectedError{Code: 0, Message: "Sparrow only delivers to Nepali mobile numbers"}
	}

	res, err := httpclient.Timeout(15*time.Second).Form(url.Values{
		"token": {settings.Token},
		"from":  {settings.From},
		"to":    {local},
		"text":  {text.Body},
	}).Post(ctx, settings.URL)
	if err != nil {
		return err
	}

	reply, decodeErr := res.JSON[sparrowReply]()
	if res.Successful() && decodeErr == nil && reply.ResponseCode == 200 {
		return nil
	}
	if res.ServerError() || res.Status == 429 {
		return res.EnsureSuccessful()
	}
	if res.ClientError() || (decodeErr == nil && reply.ResponseCode != 0) {
		return &SparrowRejectedError{Code: max(reply.ResponseCode, res.Status), Message: reply.Response}
	}

	return fmt.Errorf("sparrow: unexpected answer (status %d)", res.Status)
}
