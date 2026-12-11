package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.Listen(HandleExample),
	laravel.Listen(LogOrderPlaced),
	laravel.Listen(LogOrderChanged),
	laravel.Listen(NotifyCustomerWhenReady),
}
