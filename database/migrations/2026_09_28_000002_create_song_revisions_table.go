package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSongRevisionsTable(ctx context.Context) error {
	return schema.Create(ctx, "song_revisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("song_id").Constrained().CascadeOnDelete()
		table.Integer("number").Unsigned()
		// 編集者が退会しても履歴は残す...
		table.ForeignID("user_id").Nullable().Constrained().NullOnDelete()
		table.String("summary").Length(200).Nullable()
		table.ForeignID("artist_id").Constrained().CascadeOnDelete()
		table.String("title").Length(200)
		table.String("title_kana").Length(200).Nullable()
		table.String("original_key").Length(4).Nullable()
		table.TinyInteger("capo").Unsigned().Default(0)
		table.SmallInteger("bpm").Unsigned().Nullable()
		table.Text("body")
		table.Timestamp("created_at").Nullable()

		table.Unique("song_id", "number")
	})
}
