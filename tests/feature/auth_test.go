package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/auth/social"
	"go.laravel.com/db"
	"go.laravel.com/mailtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreSentToLoginFromMemberPages(t *testing.T) {
	client := tests.New(t)

	for _, path := range []string{"/dashboard", "/songs/create", "/songs/from-audio", "/setlists", "/settings/profile", "/settings/password", "/settings/appearance", "/admin"} {
		client.WithoutRedirects().Get(path).AssertRedirect("/login")
	}
}

func TestPeopleCanRegister(t *testing.T) {
	client := tests.New(t)

	client.WithoutRedirects().Post("/register", url.Values{
		"name":                  {"山田太郎"},
		"email":                 {"Yamada@Example.com"},
		"password":              {"secret-pass-123"},
		"password_confirmation": {"secret-pass-123"},
	}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"name": "山田太郎", "email": "yamada@example.com", "is_admin": false})
}

func TestRegistrationValidatesInJapanese(t *testing.T) {
	client := tests.New(t)
	existing := client.Create(factories.User)

	client.From("/register").Post("/register", url.Values{
		"name":                  {""},
		"email":                 {existing.Email},
		"password":              {"short"},
		"password_confirmation": {"different"},
	}).
		AssertInvalidMessage("name", "名前を入力してください。").
		AssertInvalidMessage("email", "このメールアドレスは登録済みです。").
		AssertInvalidMessage("password", "パスワードは8文字以上にしてください。")
}

func TestUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.WithoutRedirects().Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.WithoutRedirects().Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestWrongPasswordsAreRejectedAndRateLimited(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	wrong := url.Values{"email": {user.Email}, "password": {"wrong-password"}}

	for range 5 {
		client.From("/login").Post("/login", wrong).
			AssertInvalidMessage("email", "メールアドレスまたはパスワードが違います。").
			AssertGuest()
	}

	// 正しいパスワードでも、回数を使い切ったあとは通さない...
	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "ログインの試行回数が多すぎます").
		AssertGuest()
}

func TestLoggedInUsersSkipTheLoginPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).WithoutRedirects().Get("/login").AssertRedirect("/dashboard")
}

func TestUsersCanResetTheirPassword(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {user.Email}}).
		AssertRedirectBackWithoutErrors()

	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d reset emails, want one", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)
	token := strings.TrimPrefix(link.Path, "/reset-password/")

	client.WithoutRedirects().Post("/reset-password", url.Values{
		"token":                 {token},
		"email":                 {user.Email},
		"password":              {"brand-new-pass"},
		"password_confirmation": {"brand-new-pass"},
	}).AssertRedirect("/login")

	client.WithoutRedirects().Post("/login", url.Values{"email": {user.Email}, "password": {"brand-new-pass"}}).
		AssertAuthenticatedAs(&user)
}

func TestForgotPasswordDoesNotRevealUnknownAddresses(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.From("/forgot-password").Post("/forgot-password", url.Values{"email": {"nobody@example.com"}}).
		AssertRedirectBackWithoutErrors()

	emails.AssertNothingSent()
}

func TestUsersCanVerifyTheirEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User.State(factories.Unverified))

	client.ActingAs(&user).Get("/verify-email").AssertOK().AssertInertia("auth/VerifyEmail")
	client.ActingAs(&user).From("/verify-email").Post("/email/verification-notification", nil).AssertRedirectBack()

	sent := emails.Queued[auth.VerificationEmail]()
	if len(sent) != 1 {
		t.Fatalf("queued %d verification emails, want one", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)

	client.ActingAs(&user).WithoutRedirects().Get(link.RequestURI()).AssertRedirect("/dashboard")

	if verified := reload[models.User](t, client, user.ID); verified.EmailVerifiedAt == nil {
		t.Error("email_verified_at was not set")
	}
}

func TestProfileCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/profile").AssertOK().AssertInertia("settings/Profile").AssertProp("hasPassword", true)

	client.ActingAs(&user).From("/settings/profile").Patch("/settings/profile", url.Values{
		"name":  {"新しい名前"},
		"email": {"new-address@example.com"},
	}).AssertRedirectBackWithoutErrors()

	updated := reload[models.User](t, client, user.ID)
	if updated.Name != "新しい名前" || updated.Email != "new-address@example.com" || updated.EmailVerifiedAt != nil {
		t.Errorf("profile = %+v, want new name/email and verification reset", updated)
	}
}

func TestProfileEmailMustBeUnique(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").Patch("/settings/profile", url.Values{
		"name":  {user.Name},
		"email": {other.Email},
	}).AssertInvalidMessage("email", "このメールアドレスは登録済みです。")

	// 自分のアドレスのままなら通る...
	client.ActingAs(&user).From("/settings/profile").Patch("/settings/profile", url.Values{
		"name":  {user.Name},
		"email": {user.Email},
	}).AssertRedirectBackWithoutErrors()

	if kept := reload[models.User](t, client, user.ID); kept.EmailVerifiedAt == nil {
		t.Error("keeping the same email should not reset verification")
	}
}

func TestAccountsCanBeDeleted(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/profile").Do(deleteForm("/settings/profile", url.Values{"password": {"wrong"}})).
		AssertInvalidMessage("password", "パスワードが違います。")
	client.AssertModelExists(&user)

	client.ActingAs(&user).WithoutRedirects().Do(deleteForm("/settings/profile", url.Values{"password": {"password"}})).
		AssertRedirect("/").
		AssertGuest()
	client.AssertModelMissing(&user)
}

func TestPasswordCanBeChanged(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/settings/password").Put("/settings/password", url.Values{
		"current_password":      {"wrong"},
		"password":              {"another-pass-1"},
		"password_confirmation": {"another-pass-1"},
	}).AssertInvalidMessage("current_password", "今のパスワードが違います。")

	client.ActingAs(&user).From("/settings/password").Put("/settings/password", url.Values{
		"current_password":      {"password"},
		"password":              {"another-pass-1"},
		"password_confirmation": {"another-pass-1"},
	}).AssertRedirectBackWithoutErrors()

	client.NewBrowser().WithoutRedirects().Post("/login", url.Values{"email": {user.Email}, "password": {"another-pass-1"}}).
		AssertAuthenticatedAs(&user)
}

func TestGoogleOnlyUsersSetAPasswordWithoutTheCurrentOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Password = nil })

	client.ActingAs(&user).Get("/settings/password").AssertOK().AssertProp("hasPassword", false)

	client.ActingAs(&user).From("/settings/password").Put("/settings/password", url.Values{
		"password":              {"first-pass-123"},
		"password_confirmation": {"first-pass-123"},
	}).AssertRedirectBackWithoutErrors()

	if updated := reload[models.User](t, client, user.ID); updated.Password == nil {
		t.Error("password was not set")
	}
}

func TestAppearancePageRenders(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/settings/appearance").AssertOK().AssertInertia("settings/Appearance")
}

func TestPeopleCanSignUpWithGoogle(t *testing.T) {
	client := tests.New(t)
	google := client.FakeSocial(social.Google, &social.Profile{
		ID:            "google-123",
		Name:          "Google 太郎",
		Email:         "google-taro@example.com",
		EmailVerified: true,
	})

	google.WithoutRedirects().Get("/auth/google/callback").AssertRedirect("/dashboard")

	user, err := model.Query[models.User]().WhereEq("email", "google-taro@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if user.Password != nil || user.EmailVerifiedAt == nil {
		t.Errorf("google user = %+v, want no password and a verified email", user)
	}
	client.AssertDatabaseHas("social_accounts", db.Values{"user_id": user.ID, "provider": "google", "provider_user_id": "google-123"})
	client.Get("/dashboard").AssertOK()

	// 2 回目は同じアカウントでログインする...
	client.Post("/logout", nil)
	client.FakeSocial(social.Google, &social.Profile{ID: "google-123", Email: "google-taro@example.com", EmailVerified: true}).
		WithoutRedirects().Get("/auth/google/callback").AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	client.AssertDatabaseCount("users", 1)
}

func TestGoogleDoesNotTakeOverAnExistingEmailAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.FakeSocial(social.Google, &social.Profile{ID: "google-999", Email: user.Email, EmailVerified: true}).
		WithoutRedirects().Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertInvalidMessage("google", "このメールアドレスは登録済みです").
		AssertGuest()

	client.AssertDatabaseEmpty("social_accounts")
}

func TestGoogleRefusesUnverifiedEmails(t *testing.T) {
	client := tests.New(t)

	client.FakeSocial(social.Google, &social.Profile{ID: "google-1", Email: "x@example.com"}).
		WithoutRedirects().Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertInvalid("google")

	client.AssertDatabaseEmpty("users")
}

func TestGoogleDeniedReturnsToLogin(t *testing.T) {
	client := tests.New(t)

	client.FakeSocialDenied(social.Google).WithoutRedirects().Get("/auth/google/callback").
		AssertRedirect("/login").
		AssertInvalidMessage("google", "Google でログインできませんでした。")
}

func TestLoggedInUsersCanConnectAndDisconnectGoogle(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).FakeSocial(social.Google, &social.Profile{ID: "google-55", Email: "other@example.com", EmailVerified: true}).
		WithoutRedirects().Get("/auth/google/callback").
		AssertRedirect("/settings/profile")
	client.AssertDatabaseHas("social_accounts", db.Values{"user_id": user.ID, "provider_user_id": "google-55"})

	client.ActingAs(&user).WithoutRedirects().Delete("/auth/google").AssertRedirect("/settings/profile")
	client.AssertDatabaseEmpty("social_accounts")
}

func TestGoogleOnlyUsersCannotDisconnect(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.Password = nil })
	client.Create(factories.SocialAccount, func(a *models.SocialAccount) { a.UserID = user.ID })

	client.ActingAs(&user).From("/settings/profile").Delete("/auth/google").
		AssertInvalidMessage("google", "パスワードを設定してください")
	client.AssertDatabaseCount("social_accounts", 1)
}

func TestAGoogleAccountCannotBeConnectedToTwoUsers(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	client.Create(factories.SocialAccount, func(a *models.SocialAccount) { a.UserID = owner.ID; a.ProviderUserID = "google-77" })
	user := client.Create(factories.User)

	client.ActingAs(&user).FakeSocial(social.Google, &social.Profile{ID: "google-77", Email: "a@example.com", EmailVerified: true}).
		WithoutRedirects().Get("/auth/google/callback").
		AssertRedirect("/settings/profile").
		AssertInvalidMessage("google", "別のユーザーに連携済み")
	client.AssertDatabaseMissing("social_accounts", db.Values{"user_id": user.ID})
}
