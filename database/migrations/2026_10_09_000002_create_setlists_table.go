package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSetlistsTable(ctx context.Context) error {
	return schema.Create(ctx, "setlists", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name").Length(100)
		table.Date("performed_on").Nullable()
		table.Timestamps()

		table.Index("user_id", "updated_at")
	})
}

func createSetlistSongTable(ctx context.Context) error {
	return schema.Create(ctx, "setlist_song", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("setlist_id").Constrained().CascadeOnDelete()
		table.ForeignID("song_id").Constrained().CascadeOnDelete()
		table.SmallInteger("position").Unsigned()
		table.Timestamp("created_at").Nullable()

		table.Unique("setlist_id", "song_id")
	})
}
