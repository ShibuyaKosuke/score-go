package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAudioAnalysesTable(ctx context.Context) error {
	return schema.Create(ctx, "audio_analyses", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Boolean("create_draft").Default(false).Comment("解析後に下書きの曲を自動で作るか")
		table.ForeignID("song_id").Nullable().Comment("自動で作った下書き").Constrained().NullOnDelete()
		table.String("status").Length(20).Default("pending")
		table.TinyInteger("retries").Unsigned().Default(0).Comment("失敗後に再解析した回数")
		table.String("original_name")
		table.String("path").Nullable().Comment("解析待ちの間だけ持つ。解析後は削除して null")
		table.JSON("result").Nullable()
		table.String("error").Nullable()
		table.Timestamp("started_at").Nullable().Comment("ワーカーが解析を始めた日時（順番待ちの時間は含めない）")
		table.Timestamp("finished_at").Nullable().Comment("解析が終わった（成功・失敗とも）日時")
		table.Timestamps()
	})
}
