package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMailsessionsTable(ctx context.Context) error {
	return schema.Create(ctx, "mail_sessions", func(table *schema.Blueprint) {
		table.ID()
		table.Text("token_hash")
		table.BigInteger("user_id").Default(0)
		table.BigInteger("expires_at_num").Default(0)
		table.Timestamps()
	})
}
