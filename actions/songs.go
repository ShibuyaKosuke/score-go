package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// CreateSong は曲を作り、その内容を第 1 版として残す（投稿・音声からの下書きのどちらでも）...
func CreateSong(ctx context.Context, song *models.Song) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Create(ctx, song); err != nil {
			return err
		}

		_, err := RecordRevision(ctx, song, &song.UserID, nil)

		return err
	})
}

// RecordRevision は今の内容を新しい版として残す。直前の版と同じ内容なら何もせず nil を返す...
func RecordRevision(ctx context.Context, song *models.Song, editorID *int64, summary *string) (*models.SongRevision, error) {
	latest, err := model.Query[models.SongRevision]().
		WhereEq("song_id", song.ID).
		OrderByDesc("number").
		First(ctx)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	number := 1
	if err == nil {
		if latest.SameContent(song) {
			return nil, nil
		}
		number = latest.Number + 1
	}

	revision := models.SongRevision{
		SongID:      song.ID,
		Number:      number,
		UserID:      editorID,
		Summary:     summary,
		ArtistID:    song.ArtistID,
		Title:       song.Title,
		TitleKana:   song.TitleKana,
		OriginalKey: song.OriginalKey,
		Capo:        song.Capo,
		BPM:         song.BPM,
		Body:        song.Body,
	}

	return &revision, model.Create(ctx, &revision)
}

// RestoreRevision は過去の版の内容に戻し、戻したこと自体を新しい版として残す...
func RestoreRevision(ctx context.Context, song *models.Song, revision *models.SongRevision, editor *models.User) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Song]().WhereEq("id", song.ID).LockForUpdate().First(ctx); err != nil {
			return err
		}

		err := model.Update(ctx, song, db.Values{
			"artist_id":    revision.ArtistID,
			"title":        revision.Title,
			"title_kana":   revision.TitleKana,
			"original_key": revision.OriginalKey,
			"capo":         revision.Capo,
			"bpm":          revision.BPM,
			"body":         revision.Body,
		})
		if err != nil {
			return err
		}

		summary := fmt.Sprintf("第 %d 版に戻す", revision.Number)
		_, err = RecordRevision(ctx, song, &editor.ID, &summary)

		return err
	})
}

// FindOrCreateArtist はアーティスト名（大文字小文字・濁点まで区別）で探し、無ければ作る...
func FindOrCreateArtist(ctx context.Context, name string, kana *string) (models.Artist, error) {
	artist, _, err := model.FirstOrCreate[models.Artist](ctx, db.Values{"name": name}, db.Values{"name_kana": kana})
	if err != nil && db.IsUniqueViolation(err) {
		return model.Query[models.Artist]().WhereEq("name", name).First(ctx)
	}

	return artist, err
}
