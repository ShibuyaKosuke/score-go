package sociallogin

import (
	"cmp"
	"context"
	"database/sql"
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

// Redirect は Google の認可画面へ送る。ログイン中に通ると連携になるので guest に限定しない...
func Redirect(r *web.Request) *web.Response {
	return social.Redirect(r, social.Google)
}

// Callback は Google から戻ってきたところ。ログイン中なら連携、そうでなければログインか新規登録...
func Callback(r *web.Request) *web.Response {
	profile, err := social.User(r, social.Google)
	if err != nil {
		var providerErr *social.ProviderError
		if errors.Is(err, social.ErrDenied) || errors.Is(err, social.ErrInvalidState) || errors.As(err, &providerErr) {
			return failed(r, "Google でログインできませんでした。もう一度お試しください。")
		}

		return web.Fail(err)
	}

	account, err := model.Query[models.SocialAccount]().
		WhereEq("provider", models.Google).
		WhereEq("provider_user_id", profile.ID).
		First(r)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return web.Fail(err)
	}
	found := err == nil

	if user := models.CurrentUser(r); user != nil {
		return connect(r, user, profile, account, found)
	}

	if found {
		if err := model.Update(r, &account, db.Values{"email": nullable(profile.Email)}); err != nil {
			return web.Fail(err)
		}

		user, err := model.Find[models.User](r, account.UserID)
		if err != nil {
			return web.Fail(err)
		}

		return login(r, &user)
	}

	return register(r, profile)
}

// Destroy は設定画面からの連携を外す。パスワードが無い人は外すとログインできなくなるので拒否する...
func Destroy(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if !user.HasPassword() {
		return web.Invalid("google", "Google の連携を解除する前にパスワードを設定してください。")
	}

	_, err := model.Query[models.SocialAccount]().
		WhereEq("user_id", user.ID).
		WhereEq("provider", models.Google).
		Delete(r)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Google の連携を解除しました。")

	return web.RedirectRoute("settings.profile")
}

func connect(r *web.Request, user *models.User, profile *social.Profile, account models.SocialAccount, found bool) *web.Response {
	if found && account.UserID != user.ID {
		return failed(r, "この Google アカウントは別のユーザーに連携済みです。")
	}

	_, _, err := model.UpdateOrCreate[models.SocialAccount](r,
		db.Values{"user_id": user.ID, "provider": models.Google},
		db.Values{"provider_user_id": profile.ID, "email": nullable(profile.Email)},
	)
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Google アカウントを連携しました。")

	return web.RedirectRoute("settings.profile")
}

// register は初めての人のアカウントを作る。
// 同じメールアドレスの既存アカウントには自動で紐付けない。メール登録は所有確認をしていないので、
// 他人のアドレスで先に作られたアカウントを Google ログインで乗っ取れてしまう（逆も同じ）...
func register(r *web.Request, profile *social.Profile) *web.Response {
	email := profile.VerifiedEmail()
	if email == "" {
		return failed(r, "Google アカウントのメールアドレスを確認できませんでした。")
	}

	exists, err := model.Query[models.User]().WhereEq("email", email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return failed(r, "このメールアドレスは登録済みです。パスワードでログインしてから、設定画面で Google を連携してください。")
	}

	var user models.User
	err = db.Transaction(r, func(ctx context.Context) error {
		now := date.Now(ctx)
		user = models.User{Name: cmp.Or(profile.Name, email), Email: email, EmailVerifiedAt: &now}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}

		return model.Create(ctx, &models.SocialAccount{
			UserID:         user.ID,
			Provider:       models.Google,
			ProviderUserID: profile.ID,
			Email:          &email,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	return login(r, &user)
}

func login(r *web.Request, user *models.User) *web.Response {
	if err := auth.Login(r, user, true); err != nil {
		return web.Fail(err)
	}

	return auth.RedirectIntendedRoute("dashboard")
}

func failed(r *web.Request, message string) *web.Response {
	route := "login"
	if models.CurrentUser(r) != nil {
		route = "settings.profile"
	}

	return web.RedirectRoute(route).WithErrors(&web.InputError{
		Fields: validation.Errors{{Field: "google", Messages: []string{message}}},
	})
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}
