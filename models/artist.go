package models

import (
	"time"
)

type Artist struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	NameKana  *string   `json:"name_kana"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Songs      []Song `json:"songs,omitzero" model:"has_many"`
	SongsCount *int   `json:"songs_count,omitzero" model:"count"`
}
