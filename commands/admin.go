package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/seeders"
	"app/models"
)

// CreateAdmin makes a platform admin, who opens shops at /admin. The
// operator runs it on the server; the password is typed at a hidden prompt,
// so it never lands in the shell history:
//
//	./app admin:create admin@example.com
//	./app admin:create --name "Asha" admin@example.com
//	./app admin:create --promote owner@example.com   # an existing account
type CreateAdmin struct {
	name    string
	promote bool
}

func (*CreateAdmin) Name() string { return "admin:create" }
func (*CreateAdmin) Description() string {
	return "Create a platform admin, or promote an existing account"
}

func (a *CreateAdmin) Flags(flags *flag.FlagSet) {
	flags.StringVar(&a.name, "name", "Chhapo Admin", "The admin's `name`")
	flags.BoolVar(&a.promote, "promote", false, "Make the existing account with this email a platform admin")
}

func (*CreateAdmin) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "EMAIL", Description: "The admin's email address", Required: true}}
}

func (a *CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	email := strings.ToLower(strings.TrimSpace(c.Args[0]))
	if !strings.Contains(email, "@") {
		return fmt.Errorf("%q isn't an email address", email)
	}

	existing, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	switch {
	case err == nil && existing.SuperAdmin:
		c.Info(email + " is already a platform admin.")

		return nil
	case err == nil && a.promote:
		if err := model.Update(ctx, &existing, db.Values{"super_admin": true}); err != nil {
			return err
		}
		c.Successf("%s is now a platform admin.", email)

		return nil
	case err == nil:
		return errors.New(email + " already has an account. Pass --promote to make that account a platform admin")
	case !db.IsNotFound(err):
		return err
	}

	password, err := c.Secret(ctx, "Password for "+email, console.Required(), console.Validate(func(answer string) error {
		if problem := seeders.WeakPassword(answer); problem != "" {
			return errors.New("the password " + problem)
		}

		return nil
	}))
	if err != nil {
		return err
	}

	if _, err := seeders.CreateAdmin(ctx, a.name, email, password); err != nil {
		return err
	}
	c.Successf("Created platform admin %s. Log in at /login.", email)

	return nil
}
