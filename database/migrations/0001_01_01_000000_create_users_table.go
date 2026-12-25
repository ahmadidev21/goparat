package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("mobile").Length(13).Unique().Nullable()
		table.String("email").Length(100).Unique().Nullable()
		table.String("name").Length(100).Nullable()
		table.String("password").Length(100).Nullable()
		table.String("type").Default("user")
		table.String("avatar").Length(100).Nullable()
		table.String("website").Nullable()
		table.String("verify_code").Length(6).Nullable()
		table.Timestamp("verified_at").Nullable()
		table.Timestamps()
		table.Timestamp("deleted_at").Nullable()
	})
}
