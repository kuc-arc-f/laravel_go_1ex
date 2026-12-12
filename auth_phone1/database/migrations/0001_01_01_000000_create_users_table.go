package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.String("password_hash")
		table.Text("otp_secret").Nullable()
		table.BigInteger("otp_enabled").Default(0)
		table.BigInteger("otp_last_counter").Default(0)
		table.RememberToken()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
