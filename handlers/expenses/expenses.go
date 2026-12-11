// Package expenses lets a shop's owner record what the shop spends (paper,
// toner, electricity, rent, salaries, repairs), so reports can show profit.
package expenses

import (
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/audit"
)

// PerPage is how many expenses one page lists.
const PerPage = 50

// DefaultDays is the span the page shows when no dates are given.
const DefaultDays = 31

type StoreExpense struct {
	SpentOn     string                 `json:"spent_on"`
	Category    models.ExpenseCategory `json:"category"`
	AmountPaisa int64                  `json:"amount_paisa"`
	Note        *string                `json:"note"`
}

func (f *StoreExpense) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SpentOn, rule.Required, rule.Regex(`^\d{4}-\d{2}-\d{2}$`).Message("Pick the date the money was spent.")).Label("date"),
		rule.Field(&f.Category, rule.Required, rule.In(models.ExpenseCategories...)),
		rule.Field(&f.AmountPaisa, rule.Required, rule.Between[int64](1, models.MaxExpensePaisa)).Label("amount"),
		rule.Field(&f.Note, rule.Max(255)),
	)
}

// CategoryTotal is what the shop spent on one category in the range.
type CategoryTotal struct {
	Category    models.ExpenseCategory `json:"category" db:"category"`
	AmountPaisa int64                  `json:"amount_paisa" db:"amount_paisa"`
	Count       int64                  `json:"count" db:"count"`
}

// Index lists the shop's expenses in a date range, newest first, with the
// totals per category.
func Index(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, models.ManageExpenses)
	if err != nil {
		return web.Fail(err)
	}

	query := r.URL.Query()
	span := actions.ParseDateRange(r, query.Get("from"), query.Get("to"), DefaultDays)

	inRange := func() *model.Builder[models.Expense] {
		return model.Query[models.Expense]().
			WhereEq("shop_id", shop.ID).
			WhereGe("spent_on", span.From).
			WhereLe("spent_on", span.To)
	}

	expenses, err := inRange().OrderByDesc("spent_on").OrderByDesc("id").Paginate(r, r.Page(PerPage))
	if err != nil {
		return web.Fail(err)
	}

	totals, err := db.Table("expenses").
		Select("category").
		SelectRaw("coalesce(sum(amount_paisa), 0)::bigint as amount_paisa").
		SelectRaw("count(*)::bigint as count").
		WhereEq("shop_id", shop.ID).
		WhereGe("spent_on", span.From).
		WhereLe("spent_on", span.To).
		GroupBy("category").
		OrderBy("category").
		Get[CategoryTotal](r)
	if err != nil {
		return web.Fail(err)
	}

	total := int64(0)
	for _, t := range totals {
		total += t.AmountPaisa
	}

	return inertia.Render("Staff/Expenses", inertia.Props{
		"shop":        shop,
		"expenses":    expenses,
		"totals":      totals,
		"total_paisa": total,
		"from":        span.From.String(),
		"to":          span.To.String(),
		"today":       date.TodayIn(r, actions.ShopLocation).String(),
		"categories":  models.ExpenseCategories,
	})
}

// Store records an expense.
func Store(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, models.ManageExpenses)
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[StoreExpense]()
	if err != nil {
		return web.Fail(err)
	}

	spent, err := date.Parse(form.SpentOn)
	if err != nil {
		return web.Invalid("spent_on", "Pick the date the money was spent.")
	}
	today := date.TodayIn(r, actions.ShopLocation)
	if spent.After(today) {
		return web.Invalid("spent_on", "The date can't be in the future.")
	}
	if spent.Before(today.AddDays(-5 * 366)) {
		return web.Invalid("spent_on", "The date is too far in the past.")
	}

	var note *string
	if form.Note != nil && strings.TrimSpace(*form.Note) != "" {
		note = new(strings.TrimSpace(*form.Note))
	}

	user := models.CurrentUser(r)
	expense := models.Expense{
		ShopID:      shop.ID,
		UserID:      new(user.ID),
		SpentOn:     spent,
		Category:    form.Category,
		AmountPaisa: form.AmountPaisa,
		Note:        note,
	}
	if err := model.Create(r, &expense); err != nil {
		return web.Fail(err)
	}

	audit.Record(r, audit.Entry{
		Action:      audit.ExpenseCreated,
		SubjectType: "expense",
		SubjectID:   audit.ID(expense.ID),
		Details:     map[string]any{"category": string(expense.Category), "amount_paisa": expense.AmountPaisa, "spent_on": expense.SpentOn.String()},
	})

	inertia.Flash(r, "toast", "Expense saved.")

	return web.Back()
}

// Destroy deletes an expense entered by mistake. Another shop's expenses
// are hidden rather than refused.
func Destroy(r *web.Request) *web.Response {
	shop, err := models.StaffShop(r, models.ManageExpenses)
	if err != nil {
		return web.Fail(err)
	}

	expense, err := model.Query[models.Expense]().WhereEq("shop_id", shop.ID).FromRoute(r, "expense")
	if err != nil {
		return web.Fail(err)
	}

	deleted, err := model.Query[models.Expense]().WhereEq("id", expense.ID).WhereEq("shop_id", shop.ID).Delete(r)
	if err != nil {
		return web.Fail(err)
	}
	if deleted == 0 {
		return web.Abort(http.StatusNotFound)
	}

	audit.Record(r, audit.Entry{
		Action:      audit.ExpenseDeleted,
		SubjectType: "expense",
		SubjectID:   audit.ID(expense.ID),
		Details:     map[string]any{"category": string(expense.Category), "amount_paisa": expense.AmountPaisa, "spent_on": expense.SpentOn.String()},
	})

	inertia.Flash(r, "toast", "Expense deleted.")

	return web.Back()
}
