package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
)

// MaxSetlistSongs は 1 つのセットリストに入れられる曲数...
const MaxSetlistSongs = 100

// Setlist は自分が演奏する曲を並べたリスト。作った本人にだけ見える...
type Setlist struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Name        string     `json:"name"`
	PerformedOn *date.Date `json:"performed_on"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Songs      []SetlistEntry `json:"songs,omitzero" model:"belongs_to_many"`
	SongsCount *int           `json:"songs_count,omitzero" model:"count"`
}

type SetlistPosition struct {
	Position  int       `json:"position"`
	CreatedAt time.Time `json:"created_at"`
}

// SetlistEntry はセットリストの 1 曲と、その並び順...
type SetlistEntry struct {
	Song
	Join SetlistPosition `json:"join" model:"join"`
}

func ManageSetlist(setlist *Setlist) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == setlist.UserID)
	}
}
