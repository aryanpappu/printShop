// Package audit records what staff and platform admins do: order moves,
// payments, price and settings changes, team and password changes, sign-ins
// and failed sign-ins. Entries never hold a customer's phone number, and
// keep only the network part of an IP address.
//
// Handlers call Record after a change is saved; the order listeners in
// listeners/audit.go record status and payment changes. A failure to write
// an entry is logged and never fails the action itself.
package audit

import (
	"context"
	"log/slog"
	"net/netip"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/pricing"
)

// Actions, grouped by the part before the dot for the activity page's
// filter.
const (
	OrderStatus       = "order.status"
	OrderPayment      = "order.payment"
	OrderCounter      = "order.counter"
	PricesUpdated     = "settings.prices"
	SettingsUpdated   = "settings.updated"
	DiscountsUpdated  = "settings.discounts"
	ServiceCreated    = "service.created"
	ServiceUpdated    = "service.updated"
	ServiceDeleted    = "service.deleted"
	ExpenseCreated    = "expense.created"
	ExpenseDeleted    = "expense.deleted"
	TeamAdded         = "team.added"
	TeamUpdated       = "team.updated"
	TeamRemoved       = "team.removed"
	TeamPasswordReset = "team.password_reset"
	AccountUpdated    = "account.updated"
	PasswordChanged   = "account.password"
	TwoFactorEnabled  = "two_factor.enabled"
	TwoFactorDisabled = "two_factor.disabled"
	TwoFactorReset    = "two_factor.reset_by_admin"
	TwoFactorCodes    = "two_factor.recovery_codes"
	TwoFactorRecovery = "two_factor.recovery_used"
	LoginSucceeded    = "auth.login"
	LoginFailed       = "auth.login_failed"
	TwoFactorFailed   = "auth.two_factor_failed"
	ShopSignedUp      = "shop.signup"
	ShopApproved      = "shop.approved"
	ShopSuspended     = "shop.suspended"
	ShopOrdersToggled = "shop.online_orders"
)

// Groups are the filters on the activity page.
var Groups = []string{"order", "settings", "service", "expense", "team", "account", "two_factor", "auth", "shop"}

// Entry is one thing to record. ShopID and UserID default to the signed-in
// user's shop and account.
type Entry struct {
	Action      string
	ShopID      *int64
	UserID      *int64
	SubjectType string
	SubjectID   string
	Details     map[string]any
}

// Record saves an entry. Call it after the change is saved and outside any
// transaction, so a failed entry can't roll the change back.
func Record(ctx context.Context, entry Entry) {
	if user := models.SignedInUser(ctx); user != nil {
		if entry.UserID == nil {
			entry.UserID = new(user.ID)
		}
		if entry.ShopID == nil && user.ShopID != nil {
			entry.ShopID = new(*user.ShopID)
		}
	}

	log := models.AuditLog{
		ShopID: entry.ShopID,
		UserID: entry.UserID,
		Action: entry.Action,
	}
	if entry.SubjectType != "" {
		log.SubjectType = new(entry.SubjectType)
	}
	if entry.SubjectID != "" {
		log.SubjectID = new(entry.SubjectID)
	}
	if len(entry.Details) > 0 {
		log.Details = new(db.NewJSON(entry.Details))
	}
	if ip := ClientIP(ctx); ip != "" {
		log.IP = new(ip)
	}

	if err := model.Create(ctx, &log); err != nil {
		slog.ErrorContext(ctx, "Couldn't write an audit log entry.", "action", entry.Action, "error", err)
	}
}

// ID formats a numeric subject ID.
func ID(id int64) string {
	return strconv.FormatInt(id, 10)
}

type ipKey struct{}

// Middleware keeps the anonymised address of each request in its context,
// so listeners that run after a commit can still record where an action
// came from.
type Middleware struct{}

func (Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	return next(r.WithContext(context.WithValue(r.Context(), ipKey{}, Anonymize(r.IP()))))
}

// ClientIP is the anonymised address of the request ctx belongs to, or "".
func ClientIP(ctx context.Context) string {
	if ip, ok := ctx.Value(ipKey{}).(string); ok {
		return ip
	}
	if r, ok := ctx.(*web.Request); ok {
		return Anonymize(r.IP())
	}

	return ""
}

// Anonymize keeps the network part of an address: the first three parts of
// an IPv4 address (a /24, such as 203.0.113.0) and the first three groups of
// an IPv6 address (a /48). Anything unreadable becomes "".
func Anonymize(raw string) string {
	addr, err := netip.ParseAddr(raw)
	if err != nil {
		return ""
	}
	addr = addr.Unmap()

	bits := 48
	if addr.Is4() {
		bits = 24
	}
	prefix, err := addr.Prefix(bits)
	if err != nil {
		return ""
	}

	return prefix.Addr().String()
}

// PriceChanges lists what changed between two price lists, as "A4 BW
// SINGLE" or "binding SPIRAL" (or "photo sheet fee") with the old and new
// price in paisa. A price added or removed has nil on the other side.
func PriceChanges(before, after pricing.Rates) map[string]any {
	changes := map[string]any{}
	note := func(key string, old, new *int64) {
		if old != nil && new != nil && *old == *new {
			return
		}
		if old == nil && new == nil {
			return
		}
		changes[key] = map[string]any{"from": old, "to": new}
	}
	lookup := func(m map[pricing.RateKey]int64, k pricing.RateKey) *int64 {
		if v, ok := m[k]; ok {
			return &v
		}
		return nil
	}

	keys := map[pricing.RateKey]bool{}
	for k := range before.PerPage {
		keys[k] = true
	}
	for k := range after.PerPage {
		keys[k] = true
	}
	for k := range keys {
		note(string(k.Size)+" "+string(k.Color)+" "+string(k.Sides), lookup(before.PerPage, k), lookup(after.PerPage, k))
	}

	for _, b := range pricing.Bindings {
		var old, new *int64
		if v, ok := before.Binding[b]; ok {
			old = &v
		}
		if v, ok := after.Binding[b]; ok {
			new = &v
		}
		note("binding "+string(b), old, new)
	}
	note("photo sheet fee", &before.CollageSheetFee, &after.CollageSheetFee)

	return changes
}
