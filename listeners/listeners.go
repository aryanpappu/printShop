package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(LogOrderPlaced),
	laravel.Listen(LogOrderChanged),
	laravel.Listen(NotifyCustomerWhenReady),
	laravel.Listen(AuditOrderChanged),
	laravel.Listen(AuditCounterOrder),
}
