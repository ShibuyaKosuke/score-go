package verification

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Notice(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntendedRoute("dashboard")
	}

	return inertia.Render("auth/VerifyEmail", inertia.Props{"email": user.Email})
}

func Resend(r *web.Request) *web.Response {
	user := r.User[models.User]()
	if user.EmailVerifiedAt != nil {
		return auth.RedirectIntendedRoute("dashboard")
	}

	if err := auth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "確認用のリンクを送りました。")

	return web.Back()
}

func Verify(r *web.Request) *web.Response {
	if _, err := auth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "メールアドレスを確認しました。")

	return auth.RedirectIntendedRoute("dashboard")
}
