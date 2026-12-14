package models

import (
	"context"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Keys は選択できるキー（メジャー・マイナー各12）...
var Keys = []string{
	"C", "Db", "D", "Eb", "E", "F", "F#", "G", "Ab", "A", "Bb", "B",
	"Cm", "C#m", "Dm", "Ebm", "Em", "Fm", "F#m", "Gm", "G#m", "Am", "Bbm", "Bm",
}

type Song struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	ArtistID    int64     `json:"artist_id"`
	Title       string    `json:"title"`
	TitleKana   *string   `json:"title_kana"`
	OriginalKey *string   `json:"original_key"`
	Capo        int       `json:"capo" db:",default"`
	BPM         *int      `json:"bpm" db:"bpm"`
	Body        string    `json:"body"`
	Views       int       `json:"views" db:",default"`
	IsPublished *bool     `json:"is_published" db:",default"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User      *User          `json:"user,omitzero" model:"belongs_to"`
	Artist    *Artist        `json:"artist,omitzero" model:"belongs_to"`
	Revisions []SongRevision `json:"revisions,omitzero" model:"has_many"`
}

func (s Song) Published() bool {
	return s.IsPublished == nil || *s.IsPublished
}

// Published は公開中の曲だけに絞る...
func PublishedSongs(q *model.Builder[Song]) *model.Builder[Song] {
	return q.WhereEq("is_published", true)
}

// VisibleTo はその人から見える曲（公開中と、自分の下書き）...
func VisibleTo(user *User) func(q *model.Builder[Song]) *model.Builder[Song] {
	return func(q *model.Builder[Song]) *model.Builder[Song] {
		if user == nil {
			return PublishedSongs(q)
		}

		return q.WhereGroup(func(q *model.Builder[Song]) *model.Builder[Song] {
			return q.WhereEq("is_published", true).OrWhereEq("user_id", user.ID)
		})
	}
}

var searchSeparator = regexp.MustCompile(`[\s　]+`)

// Search は曲名・読み・アーティスト名・読みの部分一致。空白区切りは AND 検索...
func Search(keyword string) func(q *model.Builder[Song]) *model.Builder[Song] {
	return func(q *model.Builder[Song]) *model.Builder[Song] {
		for _, word := range searchSeparator.Split(strings.TrimSpace(keyword), -1) {
			if word == "" {
				continue
			}

			like := "%" + escapeLike(word) + "%"
			q = q.WhereGroup(func(q *model.Builder[Song]) *model.Builder[Song] {
				return q.WhereLike("title", like, false).
					OrWhereLike("title_kana", like, false).
					OrWhereHas("artist", func(a *model.Builder[Artist]) *model.Builder[Artist] {
						return a.WhereGroup(func(a *model.Builder[Artist]) *model.Builder[Artist] {
							return a.WhereLike("name", like, false).OrWhereLike("name_kana", like, false)
						})
					})
			})
		}

		return q
	}
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

var keyPattern = regexp.MustCompile(`^([A-G])([#b]?)(m?)$`)

// NormalizeKey は異名同音のキー名（C# / D#m など）を Keys の表記にそろえる。読めなければ nil...
func NormalizeKey(key string) *string {
	m := keyPattern.FindStringSubmatch(key)
	if m == nil {
		return nil
	}

	minor := m[3] == "m"
	want := pitch(m[1] + m[2])

	for _, candidate := range Keys {
		isMinor := strings.HasSuffix(candidate, "m")
		if isMinor == minor && pitch(strings.TrimSuffix(candidate, "m")) == want {
			return &candidate
		}
	}

	return nil
}

func pitch(name string) int {
	base := map[byte]int{'C': 0, 'D': 2, 'E': 4, 'F': 5, 'G': 7, 'A': 9, 'B': 11}[name[0]]

	if strings.Contains(name, "#") {
		base++
	}
	if strings.Contains(name[1:], "b") {
		base--
	}

	return (base + 12) % 12
}

func ViewSong(song *Song) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(CanViewSong(user, song))
	}
}

// CanViewSong は未ログイン（user が nil）でも使う...
func CanViewSong(user *User, song *Song) bool {
	return song.Published() || (user != nil && user.ID == song.UserID)
}

// UpdateSong は公開中の譜面ならログインしていれば誰でも直せる（履歴が残るので戻せる）。下書きは投稿者だけ...
func UpdateSong(song *Song) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(song.Published() || user.ID == song.UserID)
	}
}

// PublishSong は公開・非公開の切り替え。投稿者だけ...
func PublishSong(song *Song) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == song.UserID)
	}
}

func DeleteSong(song *Song) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == song.UserID)
	}
}

// SameSongs は音声のタグと同じ楽曲（曲名が一致し、タグにアーティストがあればそれも一致）。見られる曲だけ...
func SameSongs(ctx context.Context, title string, artist *string, user *User) ([]Song, error) {
	return model.Query[Song]().
		Scope(VisibleTo(user)).
		WhereEq("title", title).
		When(artist != nil, func(q *model.Builder[Song]) *model.Builder[Song] {
			return q.WhereHas("artist", func(a *model.Builder[Artist]) *model.Builder[Artist] { return a.WhereEq("name", *artist) })
		}).
		With("artist").
		OrderByDesc("is_published").
		OrderByDesc("views").
		Limit(3).
		Get(ctx)
}
