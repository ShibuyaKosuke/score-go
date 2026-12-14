package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSongViewSettingsTable(ctx context.Context) error {
	return schema.Create(ctx, "song_view_settings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("song_id").Constrained().CascadeOnDelete()
		table.TinyInteger("transpose").Default(0).Comment("原曲キーからの移調（半音, -6〜5）")
		table.TinyInteger("capo").Unsigned().Comment("表示するカポ位置")
		table.Timestamps()

		table.Unique("user_id", "song_id")
	})
}
