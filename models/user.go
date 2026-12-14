package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/mail"
)

// ViewerSettings は譜面ページの表示状態（全曲共通）...
type ViewerSettings struct {
	FontSize     *int  `json:"fontSize,omitempty"`
	Speed        *int  `json:"speed,omitempty"`
	ShowDiagrams *bool `json:"showDiagrams,omitempty"`
}

type User struct {
	ID              int64                    `json:"id"`
	Name            string                   `json:"name"`
	Email           string                   `json:"-"`
	EmailVerifiedAt *time.Time               `json:"-"`
	Password        *string                  `json:"-"`
	ViewerSettings  *db.JSON[ViewerSettings] `json:"-"`
	IsAdmin         bool                     `json:"-" db:",default"`
	RememberToken   *string                  `json:"-"`
	CreatedAt       time.Time                `json:"-"`
	UpdatedAt       time.Time                `json:"-"`

	Songs         []Song          `json:"songs,omitzero" model:"has_many"`
	FavoriteSongs []Song          `json:"favorite_songs,omitzero" model:"belongs_to_many,table=favorites"`
	Setlists      []Setlist       `json:"setlists,omitzero" model:"has_many"`
	AudioAnalyses []AudioAnalysis `json:"audio_analyses,omitzero" model:"has_many"`

	SongsCount         *int            `json:"songs_count,omitzero" model:"count"`
	AudioAnalysesCount *int            `json:"audio_analyses_count,omitzero" model:"count"`
	SocialAccounts     []SocialAccount `json:"social_accounts,omitzero" model:"has_many"`
}

var _ auth.Authenticatable = User{}

// User を JSON にすると id と name だけになる（曲の投稿者などで他人に見えるため）。
// 本人に見せる項目は Me、管理画面で見せる項目は AdminUser で明示して渡す...

// Me はログイン中の本人の情報（共有 props の auth.user）...
type Me struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	IsAdmin         bool       `json:"is_admin"`
}

func (u *User) Me() *Me {
	if u == nil {
		return nil
	}

	return &Me{ID: u.ID, Name: u.Name, Email: u.Email, EmailVerifiedAt: u.EmailVerifiedAt, IsAdmin: u.IsAdmin}
}

// AdminUser は管理画面のユーザー一覧の 1 行...
type AdminUser struct {
	ID                 int64     `json:"id"`
	Name               string    `json:"name"`
	Email              string    `json:"email"`
	IsAdmin            bool      `json:"is_admin"`
	SongsCount         int       `json:"songs_count"`
	AudioAnalysesCount int       `json:"audio_analyses_count"`
	CreatedAt          time.Time `json:"created_at"`
}

func (u User) Admin() AdminUser {
	count := func(n *int) int {
		if n == nil {
			return 0
		}

		return *n
	}

	return AdminUser{
		ID: u.ID, Name: u.Name, Email: u.Email, IsAdmin: u.IsAdmin,
		SongsCount: count(u.SongsCount), AudioAnalysesCount: count(u.AudioAnalysesCount), CreatedAt: u.CreatedAt,
	}
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	if u.Password == nil {
		return ""
	}

	return *u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name, Email: u.Email}
}

func (u User) HasVerifiedEmail() bool {
	return u.EmailVerifiedAt != nil
}

func (u User) EmailForVerification() string {
	return u.Email
}

// HasPassword は false なら Google だけで登録した人...
func (u User) HasPassword() bool {
	return u.Password != nil
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

func Admin() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin)
	}
}
