package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Text("password_hash")
		table.BigInteger("email_verified").Default(0)
		table.Timestamp("email_verified_at").Nullable()
		table.RememberToken()
		table.Timestamps()
	})
}
