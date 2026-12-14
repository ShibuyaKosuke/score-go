package models

import (
	"time"
)

// SongRevision はコード譜のある時点の内容。編集のたびに 1 版ずつ増える...
type SongRevision struct {
	ID          int64     `json:"id"`
	SongID      int64     `json:"song_id"`
	Number      int       `json:"number"`
	UserID      *int64    `json:"user_id"`
	Summary     *string   `json:"summary"`
	ArtistID    int64     `json:"artist_id"`
	Title       string    `json:"title"`
	TitleKana   *string   `json:"title_kana"`
	OriginalKey *string   `json:"original_key"`
	Capo        int       `json:"capo"`
	BPM         *int      `json:"bpm" db:"bpm"`
	Body        string    `json:"body"`
	CreatedAt   time.Time `json:"created_at"`

	User   *User   `json:"user,omitzero" model:"belongs_to"`
	Artist *Artist `json:"artist,omitzero" model:"belongs_to"`
}

func (SongRevision) RouteKeyName() string {
	return "number"
}

// SameContent は版として残す項目（公開・非公開は投稿者の設定なので含めない）が同じか...
func (r SongRevision) SameContent(s *Song) bool {
	return r.ArtistID == s.ArtistID &&
		r.Title == s.Title &&
		eqPtr(r.TitleKana, s.TitleKana) &&
		eqPtr(r.OriginalKey, s.OriginalKey) &&
		r.Capo == s.Capo &&
		eqPtr(r.BPM, s.BPM) &&
		r.Body == s.Body
}

func eqPtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}
