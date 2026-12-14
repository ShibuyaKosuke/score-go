package profile

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type UpdateProfile struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *UpdateProfile) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message("名前を入力してください。"),
			rule.Max(255).Message("名前は255文字以内で入力してください。"),
		),
		rule.Field(&f.Email,
			rule.Required.Message("メールアドレスを入力してください。"),
			rule.Email.Message("メールアドレスの形式が正しくありません。"),
			rule.Max(255),
			model.Unique[models.User]().Ignore(models.CurrentUser(r)).Message("このメールアドレスは登録済みです。"),
		),
	), nil
}

// DeleteAccount は退会の確認。Google だけで登録した人はパスワードが無いので、メールアドレスの入力で確かめる...
type DeleteAccount struct {
	Password string `json:"password"`
}

func (f *DeleteAccount) Rules(r *web.Request) (validation.Rules, error) {
	user := models.CurrentUser(r)
	if !user.HasPassword() {
		return validation.For(f, rule.Field(&f.Password,
			rule.Required.Message("メールアドレスを入力してください。"),
			rule.In(user.Email).Message("メールアドレスが違います。"),
		)), nil
	}

	return validation.For(f, rule.Field(&f.Password,
		rule.Required.Message("パスワードを入力してください。"),
		auth.CurrentPassword.Message("パスワードが違います。"),
	)), nil
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	connected, err := model.Query[models.SocialAccount]().
		WhereEq("user_id", user.ID).
		WhereEq("provider", models.Google).
		Exists(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("settings/Profile", inertia.Props{
		"hasPassword":     user.HasPassword(),
		"googleConnected": connected,
		"googleLogin":     config.From(r).Social.Google != nil,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateProfile]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	values := db.Values{"name": form.Name, "email": form.Email}
	if form.Email != user.Email {
		values["email_verified_at"] = nil
	}

	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "プロフィールを保存しました。")

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if _, err := r.Validate[DeleteAccount](); err != nil {
		return web.Fail(err)
	}

	user := *models.CurrentUser(r)

	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.Redirect("/")
}
