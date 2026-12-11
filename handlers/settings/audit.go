package settings

import (
	"go.laravel.com/web"

	"app/models"
	"app/support/audit"
	"app/support/pricing"
)

// recordSettings writes what an owner changed on the settings page to the
// activity log: the shop's details and online-order switch, and each price
// that changed with its old and new value.
func recordSettings(r *web.Request, before models.Shop, form UpdateSettings, oldRates, newRates pricing.Rates) {
	details := map[string]any{}
	if before.Name != form.Name {
		details["name"] = map[string]any{"from": before.Name, "to": form.Name}
	}
	if before.Address != form.Address {
		details["address"] = map[string]any{"from": before.Address, "to": form.Address}
	}
	if before.Phone != form.Phone {
		details["phone"] = map[string]any{"from": before.Phone, "to": form.Phone}
	}
	if accepting := before.AcceptingOrders == nil || *before.AcceptingOrders; accepting != form.AcceptingOrders {
		details["accepting_orders"] = map[string]any{"from": accepting, "to": form.AcceptingOrders}
	}
	if len(details) > 0 {
		audit.Record(r, audit.Entry{Action: audit.SettingsUpdated, SubjectType: "shop", SubjectID: audit.ID(before.ID), Details: details})
	}

	if changes := audit.PriceChanges(oldRates, newRates); len(changes) > 0 {
		audit.Record(r, audit.Entry{Action: audit.PricesUpdated, SubjectType: "shop", SubjectID: audit.ID(before.ID), Details: changes})
	}
}
