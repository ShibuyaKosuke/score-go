package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// PHP 版の database 通知と同じ形にしておく（データ移行のため）...
func createNotificationsTable(ctx context.Context) error {
	return schema.Create(ctx, "notifications", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("type")
		table.Morphs("notifiable")
		table.Text("data")
		table.Timestamp("read_at").Nullable()
		table.Timestamps()
	})
}
