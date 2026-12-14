package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSongsTable(ctx context.Context) error {
	return schema.Create(ctx, "songs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("artist_id").Constrained().CascadeOnDelete()
		table.String("title").Length(200)
		table.String("title_kana").Length(200).Nullable()
		table.String("original_key").Length(4).Nullable()
		table.TinyInteger("capo").Unsigned().Default(0)
		table.SmallInteger("bpm").Unsigned().Nullable()
		table.Text("body")
		table.Integer("views").Unsigned().Default(0)
		table.Boolean("is_published").Default(true)
		table.Timestamps()

		table.Index("is_published", "views")
		table.Index("is_published", "created_at")
	})
}

func createFavoritesTable(ctx context.Context) error {
	return schema.Create(ctx, "favorites", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("song_id").Constrained().CascadeOnDelete()
		table.Timestamp("created_at").Nullable()

		table.Primary("user_id", "song_id")
	})
}
