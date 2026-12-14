package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/appearance"
	"app/handlers/passwords"
	"app/handlers/passwordsettings"
	"app/handlers/profile"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/sociallogin"
	"app/handlers/verification"
)

func Web(route *routing.Router, cfg *config.Config) {
	songRoutes(route)
	authRoutes(route)
	settingsRoutes(route)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

func authRoutes(route *routing.Router) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
		route.Get("/forgot-password", passwords.ShowForgotPassword).Name("password.request")
		route.Post("/forgot-password", passwords.SendResetLink).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("password-reset"))
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", passwords.ResetPassword)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/verify-email", verification.Notice).Name("verification.notice")
		route.Post("/email/verification-notification", verification.Resend).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/verify-email/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
		route.Delete("/auth/google", sociallogin.Destroy).Name("auth.google.disconnect")
	})

	// ログイン中に通ると連携になるので guest に限定しない...
	route.Get("/auth/google/redirect", sociallogin.Redirect).Name("auth.google.redirect")
	route.Get("/auth/google/callback", sociallogin.Callback).Name("auth.google.callback")

	route.Post("/logout", sessions.Destroy).Name("logout")
}

func settingsRoutes(route *routing.Router) {
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Redirect("/settings", "/settings/profile")
		route.Get("/settings/profile", profile.Edit).Name("settings.profile")
		route.Patch("/settings/profile", profile.Update)
		route.Delete("/settings/profile", profile.Destroy)
		route.Get("/settings/password", passwordsettings.Edit).Name("settings.password")
		route.Put("/settings/password", passwordsettings.Update)
		route.Get("/settings/appearance", appearance.Edit).Name("settings.appearance")
	})
}
