package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createArtistsTable(ctx context.Context) error {
	return schema.Create(ctx, "artists", func(table *schema.Blueprint) {
		table.ID()
		// ハ・バ・は を別の名前として扱う...
		table.String("name").Length(100).Collation("utf8mb4_bin").Unique()
		table.String("name_kana").Length(100).Nullable().Index()
		table.Timestamps()
	})
}
