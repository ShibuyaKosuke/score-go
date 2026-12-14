package seeders

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

// AdminEmail は管理者アカウント...
const AdminEmail = "kosukeshibuya@gmail.com"

// users は管理者アカウント。本番でも `db:seed users` で流せるよう、何度流しても同じ結果にする。
// パスワードはコードに置かない。新しく作るときだけ生成して一度だけ表示し、すでにあるアカウントのパスワードは変えない...
func users(ctx context.Context) error {
	user, err := model.Query[models.User]().WhereEq("email", AdminEmail).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		password := str.Password(20)
		hashed, err := hash.Make(ctx, password)
		if err != nil {
			return err
		}

		now := date.Now(ctx)
		user = models.User{Name: "渋谷康介", Email: AdminEmail, Password: &hashed, EmailVerifiedAt: &now}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		fmt.Fprintf(os.Stderr, "管理者 %s を作成しました。初期パスワード（この一度だけ表示）: %s\n", AdminEmail, password)
	} else if err != nil {
		return err
	}

	return model.Update(ctx, &user, db.Values{"is_admin": true})
}
