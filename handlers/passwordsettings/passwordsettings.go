package passwordsettings

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/registrations"
	"app/models"
)

type UpdatePassword struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

// Rules では Google だけで登録した人は初めてのパスワード設定なので、今のパスワードを聞かない...
func (f *UpdatePassword) Rules(r *web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.When(models.CurrentUser(r).HasPassword(),
			rule.Required.Message("今のパスワードを入力してください。"),
			auth.CurrentPassword.Message("今のパスワードが違います。"),
		)),
		registrations.PasswordRules(&f.Password),
	), nil
}

func Edit(r *web.Request) *web.Response {
	return inertia.Render("settings/Password", inertia.Props{
		"hasPassword": models.CurrentUser(r).HasPassword(),
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePassword]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "パスワードを保存しました。")

	return web.Back()
}
