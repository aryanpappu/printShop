package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&PruneUploadsCommand{},
	&CreateAdmin{},
	&ResetDemo{},
	&PruneAuditLogCommand{},
}
