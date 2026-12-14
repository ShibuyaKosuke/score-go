package models

import "time"

// SongViewSetting は曲ごとに保存するキー・カポの表示状態（ログインユーザー単位）...
type SongViewSetting struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	SongID    int64     `json:"song_id"`
	Transpose int       `json:"transpose"`
	Capo      int       `json:"capo"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
