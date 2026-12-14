package registrations

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SignUp struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *SignUp) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name,
			rule.Required.Message("名前を入力してください。"),
			rule.Max(255).Message("名前は255文字以内で入力してください。"),
		),
		rule.Field(&f.Email,
			rule.Required.Message("メールアドレスを入力してください。"),
			rule.Email.Message("メールアドレスの形式が正しくありません。"),
			rule.Max(255).Message("メールアドレスは255文字以内で入力してください。"),
			model.Unique[models.User]().Message("このメールアドレスは登録済みです。"),
		),
		PasswordRules(&f.Password),
	)
}

// PasswordRules は新しいパスワードの規則（登録・再設定・変更で共通）...
func PasswordRules(password *string) validation.FieldRules {
	return rule.Field(password,
		rule.Required.Message("パスワードを入力してください。"),
		rule.Min(8).Message("パスワードは8文字以上にしてください。"),
		hash.Password,
		rule.Confirmed.Message("確認用のパスワードが一致しません。"),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("auth/Register", inertia.Props{
		"googleLogin": config.From(r).Social.Google != nil,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SignUp]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: &hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}
