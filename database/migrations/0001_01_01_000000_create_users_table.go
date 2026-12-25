package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()

		// Registration identifiers
		table.String("mobile").Length(13).Unique().Nullable()
		table.String("email").Length(100).Unique().Nullable()

		// User information
		table.String("name").Length(100).Nullable()
		table.String("password").Length(255)
		table.String("type").Default("user")
		table.String("avatar").Length(255).Nullable()
		table.String("website").Nullable()

		// Account verification
		table.String("verify_code").Length(255).Nullable()
		table.Timestamp("verification_expires_at").Nullable()
		table.Timestamp("verified_at").Nullable()

		// Timestamps
		table.Timestamps()
		table.Timestamp("deleted_at").Nullable()
	})
}
