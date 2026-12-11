package feature_test

import (
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

func accountPath(account models.CreditAccount) string {
	return "/staff/accounts/" + strconv.FormatInt(account.ID, 10)
}

func openAccount(t *testing.T, client *laraveltest.Client, owner models.User, name string, limitPaisa int64) models.CreditAccount {
	t.Helper()

	client.ActingAs(&owner).WithoutRedirects().PostJSON("/staff/accounts", map[string]any{
		"name":               name,
		"phone":              "9801234567",
		"organisation":       "Bal Mandir School",
		"credit_limit_paisa": limitPaisa,
		"notes":              "Pays at month end",
	}).AssertValid()

	account, err := model.Query[models.CreditAccount]().WhereEq("name", name).Latest("id").First(client.Context())
	if err != nil {
		t.Fatalf("load account: %v", err)
	}

	return account
}

func balanceOf(t *testing.T, client *laraveltest.Client, account models.CreditAccount) int64 {
	t.Helper()

	balance, err := actions.AccountBalance(client.Context(), account.ID)
	if err != nil {
		t.Fatalf("balance: %v", err)
	}

	return balance
}

func TestOwnersOpenAccountsAndStaffUseThem(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	staff := staffOf(client, shop)

	client.ActingAs(&staff).PostJSON("/staff/accounts", map[string]any{"name": "Ram"}).AssertForbidden()
	client.ActingAs(&owner).WithHeader("Accept", "application/json").
		PostJSON("/staff/accounts", map[string]any{"name": "", "credit_limit_paisa": -1}).
		AssertUnprocessable().AssertInvalid("name", "credit_limit_paisa")

	account := openAccount(t, client, owner, "Bal Mandir", 0)
	if account.ShopID != shop.ID || account.Organisation != "Bal Mandir School" {
		t.Fatalf("account = %+v", account)
	}

	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	client.ActingAs(&staff).WithoutRedirects().From(orderPath(order)).
		PostJSON(orderPath(order)+"/account", map[string]any{"credit_account_id": account.ID}).AssertValid()

	charged := reloadOrder(t, client, order)
	if charged.PaymentStatus != models.Paid || charged.PaymentMethod != models.MethodAccount || charged.CreditAccountID == nil || *charged.CreditAccountID != account.ID {
		t.Fatalf("order after charging: %s by %s on %v", charged.PaymentStatus, charged.PaymentMethod, charged.CreditAccountID)
	}
	if got := balanceOf(t, client, account); got != order.TotalPaisa {
		t.Errorf("balance = %d, want %d", got, order.TotalPaisa)
	}

	// The same order can't be charged twice.
	client.ActingAs(&staff).WithHeader("Accept", "application/json").
		PostJSON(orderPath(order)+"/account", map[string]any{"credit_account_id": account.ID}).
		AssertUnprocessable().AssertInvalid("credit_account_id")
	// And can't be unmarked as paid behind the account's back.
	client.ActingAs(&staff).WithoutRedirects().
		PatchJSON(orderPath(order), map[string]any{"payment_status": "UNPAID"}).
		AssertInvalidMessage("payment_status", "credit account")

	// Staff record a payment towards it.
	client.ActingAs(&staff).WithoutRedirects().From(accountPath(account)).
		PostJSON(accountPath(account)+"/payments", map[string]any{"amount_paisa": 150, "method": "CASH", "note": "part"}).AssertValid()
	if got := balanceOf(t, client, account); got != order.TotalPaisa-150 {
		t.Errorf("balance after paying = %d", got)
	}
	client.ActingAs(&staff).WithHeader("Accept", "application/json").
		PostJSON(accountPath(account)+"/payments", map[string]any{"amount_paisa": 0, "method": "ACCOUNT"}).
		AssertUnprocessable().AssertInvalid("amount_paisa", "method")

	client.ActingAs(&staff).Get("/staff/accounts").AssertOK().AssertInertia("Staff/Accounts/Index").
		AssertProp("accounts.0.balance_paisa", order.TotalPaisa-150).
		AssertProp("can_manage", false)
	client.ActingAs(&staff).Get(accountPath(account)).AssertOK().AssertInertia("Staff/Accounts/Show")
}

func TestOrdersComeOffAnAccountWhenTakenOffOrCancelled(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	account := openAccount(t, client, owner, "Office", 0)

	first := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	second := placeOrder(t, client, shop, pdfFile("b.pdf", 1))
	for _, order := range []models.Order{first, second} {
		client.ActingAs(&owner).WithoutRedirects().From(orderPath(order)).
			PostJSON(orderPath(order)+"/account", map[string]any{"credit_account_id": account.ID}).AssertValid()
	}
	if got := balanceOf(t, client, account); got != first.TotalPaisa+second.TotalPaisa {
		t.Fatalf("balance = %d", got)
	}

	client.ActingAs(&owner).WithoutRedirects().From(orderPath(first)).Delete(orderPath(first) + "/account").AssertValid()
	off := reloadOrder(t, client, first)
	if off.PaymentStatus != models.Unpaid || off.CreditAccountID != nil || off.PaidAt != nil {
		t.Errorf("taken off: %s, account %v", off.PaymentStatus, off.CreditAccountID)
	}

	client.ActingAs(&owner).WithoutRedirects().PatchJSON(orderPath(second), map[string]any{"status": "CANCELLED"}).AssertValid()
	if got := balanceOf(t, client, account); got != 0 {
		t.Errorf("balance after taking off and cancelling = %d", got)
	}
	client.AssertDatabaseHas("credit_entries", db.Values{"order_id": second.ID, "kind": "reversal", "amount_paisa": -second.TotalPaisa})
}

func TestAccountLimitsArchivingAndOtherShops(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	staff := staffOf(client, shop)
	limited := openAccount(t, client, owner, "Small", 300)

	order := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	updateOrder(t, client, order, db.Values{"total_paisa": 500})
	client.ActingAs(&staff).WithHeader("Accept", "application/json").
		PostJSON(orderPath(order)+"/account", map[string]any{"credit_account_id": limited.ID}).
		AssertUnprocessable().AssertInvalidMessage("credit_account_id", "credit limit")

	client.ActingAs(&owner).WithoutRedirects().From(accountPath(limited)).PutJSON(accountPath(limited), map[string]any{
		"name": "Small", "credit_limit_paisa": 300, "archived": true,
	}).AssertValid()
	updateOrder(t, client, order, db.Values{"total_paisa": 200})
	client.ActingAs(&staff).WithHeader("Accept", "application/json").
		PostJSON(orderPath(order)+"/account", map[string]any{"credit_account_id": limited.ID}).
		AssertUnprocessable().AssertInvalidMessage("credit_account_id", "closed")

	other := openShop(t, client)
	otherAccount := openAccount(t, client, ownerOf(client, other), "Theirs", 0)
	client.ActingAs(&staff).WithHeader("Accept", "application/json").
		PostJSON(orderPath(order)+"/account", map[string]any{"credit_account_id": otherAccount.ID}).
		AssertUnprocessable().AssertInvalid("credit_account_id")
	client.ActingAs(&staff).Get(accountPath(otherAccount)).AssertNotFound()
	client.ActingAs(&staff).PostJSON(accountPath(otherAccount)+"/payments", map[string]any{"amount_paisa": 100, "method": "CASH"}).AssertNotFound()

	if unpaid := reloadOrder(t, client, order); unpaid.PaymentStatus != models.Unpaid {
		t.Errorf("order is %s", unpaid.PaymentStatus)
	}
}

func TestAccountStatementsGoByBSMonth(t *testing.T) {
	client := newClient(t)
	shop := openShop(t, client)
	owner := ownerOf(client, shop)
	account := openAccount(t, client, owner, "Monthly", 0)

	// Kartik 2083, then Mangsir 2083.
	client.TravelTo(atNepalNoon(t, "2083-07-10"))
	kartik := placeOrder(t, client, shop, pdfFile("a.pdf", 1))
	client.ActingAs(&owner).WithoutRedirects().From(orderPath(kartik)).
		PostJSON(orderPath(kartik)+"/account", map[string]any{"credit_account_id": account.ID}).AssertValid()

	client.TravelTo(atNepalNoon(t, "2083-08-05"))
	client.ActingAs(&owner).WithoutRedirects().From(accountPath(account)).
		PostJSON(accountPath(account)+"/payments", map[string]any{"amount_paisa": 100, "method": "BANK"}).AssertValid()

	mangsir := client.ActingAs(&owner).Get(accountPath(account)+"?month=2083-08").AssertOK().
		AssertProp("statement.year", 2083).
		AssertProp("statement.month", 8).
		AssertProp("statement.opening_paisa", kartik.TotalPaisa).
		AssertProp("statement.payments_paisa", 100).
		AssertProp("statement.closing_paisa", kartik.TotalPaisa-100)
	if lines := mangsir.Prop[[]any]("statement.lines"); len(lines) != 1 {
		t.Errorf("Mangsir has %d lines", len(lines))
	}

	client.ActingAs(&owner).Get(accountPath(account)+"?month=2083-07").
		AssertProp("statement.opening_paisa", 0).
		AssertProp("statement.charges_paisa", kartik.TotalPaisa)
}
