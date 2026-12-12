package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOtpsessionsTable(ctx context.Context) error {
	return schema.Create(ctx, "otp_sessions", func(table *schema.Blueprint) {
		table.ID()
		table.Binary("token_hash");
		table.BigInteger("user_id").Default(0)
		table.BigInteger("pending").Default(0)
		table.BigInteger("expires_at_num").Default(0)
		table.Timestamps()
	})
}
