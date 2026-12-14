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
	Email           string                   `json:"email"`
	EmailVerifiedAt *time.Time               `json:"email_verified_at"`
	Password        *string                  `json:"-"`
	ViewerSettings  *db.JSON[ViewerSettings] `json:"-"`
	IsAdmin         bool                     `json:"is_admin" db:",default"`
	RememberToken   *string                  `json:"-"`
	CreatedAt       time.Time                `json:"created_at"`
	UpdatedAt       time.Time                `json:"updated_at"`

	Songs          []Song          `json:"songs,omitzero" model:"has_many"`
	FavoriteSongs  []Song          `json:"favorite_songs,omitzero" model:"belongs_to_many,table=favorites"`
	Setlists       []Setlist       `json:"setlists,omitzero" model:"has_many"`
	AudioAnalyses  []AudioAnalysis `json:"audio_analyses,omitzero" model:"has_many"`
	SocialAccounts []SocialAccount `json:"social_accounts,omitzero" model:"has_many"`
}

var _ auth.Authenticatable = User{}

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
