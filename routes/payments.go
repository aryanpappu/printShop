package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/handlers/creditaccounts"
	"app/handlers/payments"
	"app/handlers/paymentsettings"
	"app/handlers/receipts"
)

// paymentRoutes registers how orders are paid and billed: the customer's QR
// "I've paid", eSewa and Khalti, receipts, payment and bill settings, and the
// shop's udharo (credit) accounts.
func paymentRoutes(route *routing.Router) {
	order := routing.UUID

	route.Post("/orders/{order}/payment-claim", payments.Claim).Where("order", order).Name("payments.claim")
	route.Get("/orders/{order}/payment-qr", payments.QR).Where("order", order).Name("payments.qr")
	route.Post("/orders/{order}/payments/esewa", payments.StartEsewa).Where("order", order).Name("payments.esewa.start")
	route.Post("/orders/{order}/payments/khalti", payments.StartKhalti).Where("order", order).Name("payments.khalti.start")
	route.Post("/orders/{order}/payments/check", payments.Check).Where("order", order).Name("payments.check")
	route.Get("/orders/{order}/receipt", receipts.Customer).Where("order", order).Name("receipts.customer")

	route.Get("/payments/{payment}/esewa", payments.EsewaForm).Where("payment", order).Name("payments.esewa.form")
	route.Get("/payments/{payment}/esewa/success", payments.EsewaSuccess).Where("payment", order).Name("payments.esewa.success")
	route.Get("/payments/{payment}/esewa/failure", payments.EsewaFailure).Where("payment", order).Name("payments.esewa.failure")
	route.Get("/payments/{payment}/khalti/return", payments.KhaltiReturn).Where("payment", order).Name("payments.khalti.return")

	route.Prefix("/staff").Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/orders/{order}/receipt", receipts.Staff).Where("order", order).Name("receipts.staff")
		route.Post("/orders/{order}/account", creditaccounts.Charge).Where("order", order).Name("creditaccounts.charge")
		route.Delete("/orders/{order}/account", creditaccounts.Uncharge).Where("order", order).Name("creditaccounts.uncharge")

		route.Put("/settings/payments", paymentsettings.Update).Name("paymentsettings.update")
		route.Put("/settings/receipts", paymentsettings.UpdateReceipts).Name("paymentsettings.receipts")
		route.Get("/settings/payment-qr", payments.StaffQR).Name("paymentsettings.qr")
		route.Post("/settings/payment-qr", paymentsettings.StoreQR).Name("paymentsettings.qr.store")
		route.Delete("/settings/payment-qr", paymentsettings.DestroyQR).Name("paymentsettings.qr.destroy")

		route.Get("/accounts", creditaccounts.Index).Name("creditaccounts.index")
		route.Post("/accounts", creditaccounts.Store).Name("creditaccounts.store")
		route.Get("/accounts/{account}", creditaccounts.Show).Where("account", routing.Number).Name("creditaccounts.show")
		route.Put("/accounts/{account}", creditaccounts.Update).Where("account", routing.Number).Name("creditaccounts.update")
		route.Post("/accounts/{account}/payments", creditaccounts.StorePayment).Where("account", routing.Number).Name("creditaccounts.payments.store")
	})
}
