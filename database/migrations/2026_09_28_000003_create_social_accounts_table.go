package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSocialAccountsTable(ctx context.Context) error {
	return schema.Create(ctx, "social_accounts", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("provider")
		table.String("provider_user_id")
		table.String("email").Nullable()
		table.Timestamps()

		table.Unique("provider", "provider_user_id")
		table.Unique("user_id", "provider")
	})
}
