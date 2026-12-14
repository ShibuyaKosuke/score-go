package songs

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
	"app/support/chordpro"
)

var errConflict = errors.New("conflict")

type SongForm struct {
	Title        string  `json:"title"`
	TitleKana    *string `json:"title_kana"`
	ArtistName   string  `json:"artist_name"`
	ArtistKana   *string `json:"artist_kana"`
	OriginalKey  *string `json:"original_key"`
	Capo         int     `json:"capo"`
	BPM          *int    `json:"bpm"`
	Body         string  `json:"body"`
	IsPublished  bool    `json:"is_published"`
	Summary      *string `json:"summary"`
	BaseRevision *int    `json:"base_revision"`
}

func (f *SongForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rules.Required("曲名"), rules.Max(200, "曲名")),
		rule.Field(&f.TitleKana, rules.Max(200, "曲名の読み")),
		rule.Field(&f.ArtistName, rules.Required("アーティスト名"), rules.Max(100, "アーティスト名")),
		rule.Field(&f.ArtistKana, rules.Max(100, "アーティスト名の読み")),
		rule.Field(&f.OriginalKey, rules.In("原曲キー", models.Keys...)),
		rule.Field(&f.Capo, rule.Present, rules.Between(0, 11, "カポ")),
		rule.Field(&f.BPM, rules.Between(20, 300, "BPM")),
		rule.Field(&f.Body, rules.Required("本文"), rules.Max(30000, "本文"), rule.Func(func(_ context.Context, field validation.Field) error {
			if len(chordpro.Chords(field.String())) == 0 {
				return field.Fail("本文にコードがありません。[C] のように角括弧でコードを書いてください。")
			}

			return nil
		})),
		rule.Field(&f.Summary, rules.Max(200, "編集内容のメモ")),
	)
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("songs/Form", inertia.Props{
		"song":       nil,
		"keys":       models.Keys,
		"canPublish": true,
		"canDelete":  false,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SongForm]()
	if err != nil {
		return web.Fail(err)
	}

	var song models.Song
	err = db.Transaction(r, func(ctx context.Context) error {
		artist, err := actions.FindOrCreateArtist(ctx, strings.TrimSpace(form.ArtistName), form.ArtistKana)
		if err != nil {
			return err
		}

		song = models.Song{UserID: models.CurrentUser(r).ID, IsPublished: &form.IsPublished}
		fill(&song, form, artist.ID)

		return actions.CreateSong(ctx, &song)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "投稿しました。")

	return web.RedirectRoute("songs.show", "song", song.ID)
}

func Edit(r *web.Request) *web.Response {
	song, err := model.Query[models.Song]().With("artist").FromRoute(r, "song")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateSong(&song)); err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	base, err := latestRevisionNumber(r, song.ID)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("songs/Form", inertia.Props{
		"song":         song,
		"baseRevision": base,
		"keys":         models.Keys,
		"canPublish":   user.ID == song.UserID,
		"canDelete":    user.ID == song.UserID,
	})
}

func Update(r *web.Request) *web.Response {
	song, err := model.FromRoute[models.Song](r, "song")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateSong(&song)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[SongForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	err = db.Transaction(r, func(ctx context.Context) error {
		// 同時に保存されたときに片方だけが通るよう、曲の行を押さえてから最新版を見る...
		if _, err := model.Query[models.Song]().WhereEq("id", song.ID).LockForUpdate().First(ctx); err != nil {
			return err
		}

		latest, err := latestRevisionNumber(ctx, song.ID)
		if err != nil {
			return err
		}
		if !samePtr(latest, form.BaseRevision) {
			return errConflict
		}

		artist, err := actions.FindOrCreateArtist(ctx, strings.TrimSpace(form.ArtistName), form.ArtistKana)
		if err != nil {
			return err
		}

		// 閲覧数を上書きしないよう、フォームの項目だけ書く...
		values := db.Values{
			"artist_id":    artist.ID,
			"title":        strings.TrimSpace(form.Title),
			"title_kana":   blankToNil(form.TitleKana),
			"original_key": blankToNil(form.OriginalKey),
			"capo":         form.Capo,
			"bpm":          form.BPM,
			"body":         form.Body,
		}
		if user.ID == song.UserID {
			values["is_published"] = form.IsPublished
		}

		if err := model.Update(ctx, &song, values); err != nil {
			return err
		}

		_, err = actions.RecordRevision(ctx, &song, &user.ID, blankToNil(form.Summary))

		return err
	})
	if errors.Is(err, errConflict) {
		return web.Invalid("conflict", "編集している間に他の人がこの曲を更新しました。入力した内容を控えてから履歴で変更を確認し、編集し直してください。")
	}
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "更新しました。")

	return web.RedirectRoute("songs.show", "song", song.ID)
}

func Destroy(r *web.Request) *web.Response {
	song, err := model.FromRoute[models.Song](r, "song")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteSong(&song)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &song); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "削除しました。")

	return web.RedirectRoute("dashboard")
}

func fill(song *models.Song, form SongForm, artistID int64) {
	song.ArtistID = artistID
	song.Title = strings.TrimSpace(form.Title)
	song.TitleKana = blankToNil(form.TitleKana)
	song.OriginalKey = blankToNil(form.OriginalKey)
	song.Capo = form.Capo
	song.BPM = form.BPM
	song.Body = form.Body
}

func latestRevisionNumber(ctx context.Context, songID int64) (*int, error) {
	latest, err := model.Query[models.SongRevision]().WhereEq("song_id", songID).OrderByDesc("number").First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &latest.Number, nil
}

func blankToNil(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}

	return s
}

func samePtr(a, b *int) bool {
	if a == nil || b == nil {
		return a == b
	}

	return *a == *b
}
