package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOtpsTable(ctx context.Context) error {
	return schema.Create(ctx, "otps", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id")
		table.Text("purpose")
		table.Text("code_hash")
		table.BigInteger("expires_at_num").Default(0)
		table.BigInteger("attempts").Default(0)
		table.Timestamps()
	})
}
