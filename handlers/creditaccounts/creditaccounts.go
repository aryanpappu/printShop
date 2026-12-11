// Package creditaccounts is the shop's udharo (credit) book: customers who
// pay monthly, what each owes, the payments they make and a monthly
// statement. Owners open, change and close accounts; any staff member may
// charge an order to an account or record a payment.
package creditaccounts

import (
	"context"
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/shoporders"
	"app/models"
	"app/support/nepalidate"
)

// AccountRow is an account in the list, with its balance.
type AccountRow struct {
	models.CreditAccount
	BalancePaisa int64 `json:"balance_paisa"`
}

// Index lists the shop's credit accounts with what each owes.
func Index(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, nil)
	if err != nil {
		return web.Fail(err)
	}

	rows, total, err := accountRows(r, shop.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Staff/Accounts/Index", inertia.Props{
		"shop":        shop,
		"accounts":    rows,
		"total_owed":  total,
		"can_manage":  canManage(r, shop),
		"methods":     models.ManualPaymentMethods,
		"bs_today":    bsToday(r),
		"time_zone":   actions.ShopTimeZone,
		"max_limit":   MaxLimitPaisa,
		"max_payment": MaxPaymentPaisa,
	})
}

func accountRows(ctx context.Context, shopID int64) ([]AccountRow, int64, error) {
	accounts, err := model.Query[models.CreditAccount]().WhereEq("shop_id", shopID).OrderBy("name").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, 0, err
	}
	balances, err := actions.AccountBalances(ctx, shopID)
	if err != nil {
		return nil, 0, err
	}

	rows := make([]AccountRow, 0, len(accounts))
	total := int64(0)
	for _, account := range accounts {
		balance := balances[account.ID]
		rows = append(rows, AccountRow{CreditAccount: account, BalancePaisa: balance})
		if balance > 0 {
			total += balance
		}
	}

	return rows, total, nil
}

// MaxLimitPaisa caps a credit limit at Rs 1 crore.
const MaxLimitPaisa int64 = 1_000_000_000

// MaxPaymentPaisa caps one recorded payment at Rs 1 crore.
const MaxPaymentPaisa int64 = 1_000_000_000

type AccountForm struct {
	Name             string  `json:"name"`
	Phone            string  `json:"phone"`
	Organisation     string  `json:"organisation"`
	CreditLimitPaisa int64   `json:"credit_limit_paisa"`
	Notes            *string `json:"notes"`
	Archived         bool    `json:"archived"`
}

func (f *AccountForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)).Label("name"),
		rule.Field(&f.Phone, rule.Max(20), rule.Regex(`^[0-9+\- ]*$`)).Label("phone"),
		rule.Field(&f.Organisation, rule.Max(100)).Label("organisation"),
		rule.Field(&f.CreditLimitPaisa, rule.Between[int64](0, MaxLimitPaisa)).Label("credit limit"),
		rule.Field(&f.Notes, rule.Max(1000)).Label("notes"),
	)
}

func (f AccountForm) values() db.Values {
	notes := f.Notes
	if notes != nil && strings.TrimSpace(*notes) == "" {
		notes = nil
	}

	return db.Values{
		"name":               strings.TrimSpace(f.Name),
		"phone":              strings.TrimSpace(f.Phone),
		"organisation":       strings.TrimSpace(f.Organisation),
		"credit_limit_paisa": f.CreditLimitPaisa,
		"notes":              notes,
	}
}

// Store opens a credit account.
func Store(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, models.ManageCreditAccounts)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AccountForm]()
	if err != nil {
		return web.Fail(err)
	}

	values := form.values()
	account := models.CreditAccount{
		ShopID:           shop.ID,
		Name:             values["name"].(string),
		Phone:            values["phone"].(string),
		Organisation:     values["organisation"].(string),
		CreditLimitPaisa: form.CreditLimitPaisa,
		Notes:            values["notes"].(*string),
	}
	if err := model.Create(r, &account); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Account for "+account.Name+" opened.")

	return web.RedirectRoute("creditaccounts.index")
}

// Update changes an account's details, or closes or reopens it. A closed
// account keeps its history and balance but takes no new charges.
func Update(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, models.ManageCreditAccounts)
	if err != nil {
		return web.Fail(err)
	}
	account, err := find(r, shop.ID)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AccountForm]()
	if err != nil {
		return web.Fail(err)
	}

	values := form.values()
	switch {
	case form.Archived && account.ArchivedAt == nil:
		values["archived_at"] = date.Now(r)
	case !form.Archived:
		values["archived_at"] = nil
	}
	if err := model.Update(r, &account, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Account saved.")

	return web.Back()
}

// Show is an account's statement for one BS month (?month=2083-08), the
// current month by default. It prints as the monthly statement.
func Show(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, nil)
	if err != nil {
		return web.Fail(err)
	}
	account, err := find(r, shop.ID)
	if err != nil {
		return web.Fail(err)
	}

	year, month := readMonth(r)
	statement, err := actions.BuildStatement(r, account, year, month)
	if err != nil {
		return web.Fail(err)
	}
	balance, err := actions.AccountBalance(r, account.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Staff/Accounts/Show", inertia.Props{
		"shop":          shop,
		"account":       AccountRow{CreditAccount: account, BalancePaisa: balance},
		"statement":     statement,
		"can_manage":    canManage(r, shop),
		"methods":       models.ManualPaymentMethods,
		"max_payment":   MaxPaymentPaisa,
		"printed_at":    actions.DayOf(date.Now(r)),
		"pan_number":    panNumber(r, shop.ID),
		"max_limit":     MaxLimitPaisa,
		"months":        monthNames(),
		"current_month": statement.CurrentMonthBS,
	})
}

type PaymentForm struct {
	AmountPaisa int64  `json:"amount_paisa"`
	Method      string `json:"method"`
	Note        string `json:"note"`
}

func (f *PaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.AmountPaisa, rule.Required, rule.Between[int64](1, MaxPaymentPaisa)).Label("amount"),
		rule.Field(&f.Method, rule.Required, rule.In(models.ManualPaymentMethods...)).Label("method"),
		rule.Field(&f.Note, rule.Max(255)).Label("note"),
	)
}

// StorePayment records money the customer paid towards their balance.
func StorePayment(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, nil)
	if err != nil {
		return web.Fail(err)
	}
	account, err := find(r, shop.ID)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[PaymentForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	_, err = actions.RecordAccountPayment(r, shop.ID, account.ID, form.AmountPaisa, form.Method, strings.TrimSpace(form.Note), new(user.ID))
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Payment recorded for "+account.Name+".")

	return web.Back()
}

type ChargeForm struct {
	CreditAccountID int64 `json:"credit_account_id"`
}

func (f *ChargeForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CreditAccountID, rule.Required).Label("account"),
	)
}

// Charge puts an order on a credit account.
func Charge(r *web.Request) *web.Response {
	order, err := shoporders.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ChargeForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	order, err = actions.ChargeOrderToAccount(r, order, form.CreditAccountID, new(user.ID))
	switch {
	case errors.Is(err, actions.ErrOverCreditLimit):
		return web.Invalid("credit_account_id", "This would take the account over its credit limit. Ask the owner to raise the limit, or take a payment first.")
	case errors.Is(err, actions.ErrAccountArchived):
		return web.Invalid("credit_account_id", "This account is closed. Ask the owner to reopen it.")
	case errors.Is(err, actions.ErrNotChargeable):
		return web.Invalid("credit_account_id", "Only an unpaid order that isn't cancelled can go on an account. Someone may have just changed it; reload to see.")
	case err != nil && isNotFound(err):
		return web.Invalid("credit_account_id", "Pick one of the shop's accounts.")
	case err != nil:
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Order "+order.Code+" put on account.")

	return web.Back()
}

// Uncharge takes an order off its account, so it's paid at the counter
// instead.
func Uncharge(r *web.Request) *web.Response {
	order, err := shoporders.Find(r)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	order, err = actions.TakeOrderOffAccount(r, order, new(user.ID))
	switch {
	case errors.Is(err, actions.ErrNotOnAccount):
		return web.Invalid("credit_account_id", "This order isn't on an account.")
	case errors.Is(err, actions.ErrNotChargeable):
		return web.Invalid("credit_account_id", "A cancelled order stays as it is.")
	case err != nil:
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Order "+order.Code+" taken off the account. It is unpaid again.")

	return web.Back()
}

func find(r *web.Request, shopID int64) (models.CreditAccount, error) {
	return model.Query[models.CreditAccount]().WhereEq("shop_id", shopID).FromRoute(r, "account")
}

func canManage(r *web.Request, shop models.Shop) bool {
	allowed, err := auth.Can(r, models.ManageCreditAccounts(&shop))

	return err == nil && allowed
}

func isNotFound(err error) bool {
	_, ok := errors.AsType[*db.NotFoundError](err)

	return ok
}

// readMonth reads ?month=YYYY-MM as a BS month, defaulting to the current
// one in Nepal.
func readMonth(r *web.Request) (int, int) {
	if d, err := nepalidate.Parse(r.URL.Query().Get("month") + "-01"); err == nil {
		return d.Year, d.Month
	}
	today, err := nepalidate.FromAD(date.Now(r).In(actions.ShopLocation))
	if err != nil {
		return nepalidate.MaxYear, 12
	}

	return today.Year, today.Month
}

func bsToday(r *web.Request) string {
	return actions.DayOf(date.Now(r)).BS
}

func panNumber(r *web.Request, shopID int64) string {
	settings, err := actions.PaymentSettings(r, shopID)
	if err != nil {
		return ""
	}

	return settings.PanNumber
}

func monthNames() []string {
	return nepalidate.MonthNames[:]
}
