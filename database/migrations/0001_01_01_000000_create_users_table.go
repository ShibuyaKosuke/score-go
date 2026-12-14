package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.String("password").Nullable().Comment("Google だけで登録した人は null")
		table.JSON("viewer_settings").Nullable().Comment("譜面ページの表示状態（全曲共通）")
		table.Boolean("is_admin").Default(false).Comment("管理者か。登録画面からは付かず admin:grant でだけ付ける")
		table.RememberToken()
		table.Timestamps()
	})
}

func createPasswordResetTokensTable(ctx context.Context) error {
	return schema.Create(ctx, "password_reset_tokens", func(table *schema.Blueprint) {
		table.String("email").Primary()
		table.String("token")
		table.Timestamp("created_at").Nullable()
	})
}
