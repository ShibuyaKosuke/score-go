package actions

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// AddSongToSetlist は末尾に足す。入っている曲や上限を超える分は何もせず false...
func AddSongToSetlist(ctx context.Context, setlist *models.Setlist, songID int64) (bool, error) {
	added := false

	err := db.Transaction(ctx, func(ctx context.Context) error {
		// 同時に足しても番号が重ならないよう、自分の行を押さえてから数える...
		if _, err := model.Query[models.Setlist]().WhereEq("id", setlist.ID).LockForUpdate().First(ctx); err != nil {
			return err
		}

		ids, err := setlistSongIDs(ctx, setlist.ID)
		if err != nil {
			return err
		}
		if slices.Contains(ids, songID) || len(ids) >= models.MaxSetlistSongs {
			return nil
		}

		err = db.Table("setlist_song").Insert(ctx, db.Values{
			"setlist_id": setlist.ID,
			"song_id":    songID,
			"position":   len(ids) + 1,
			"created_at": date.Now(ctx),
		})
		if err != nil {
			return err
		}

		added = true

		return touch(ctx, setlist)
	})

	return added, err
}

func RemoveSongFromSetlist(ctx context.Context, setlist *models.Setlist, songID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Table("setlist_song").WhereEq("setlist_id", setlist.ID).WhereEq("song_id", songID).Delete(ctx)
		if err != nil {
			return err
		}

		ids, err := setlistSongIDs(ctx, setlist.ID)
		if err != nil {
			return err
		}

		return renumber(ctx, setlist, ids)
	})
}

// MoveSongInSetlist は曲を index 番目（0 始まり）へ動かす...
func MoveSongInSetlist(ctx context.Context, setlist *models.Setlist, songID int64, index int) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		ids, err := setlistSongIDs(ctx, setlist.ID)
		if err != nil {
			return err
		}

		from := slices.Index(ids, songID)
		if from < 0 {
			return nil
		}

		ids = slices.Delete(ids, from, from+1)
		ids = slices.Insert(ids, max(0, min(index, len(ids))), songID)

		return renumber(ctx, setlist, ids)
	})
}

func setlistSongIDs(ctx context.Context, setlistID int64) ([]int64, error) {
	return db.Table("setlist_song").WhereEq("setlist_id", setlistID).OrderBy("position").OrderBy("id").Pluck[int64](ctx, "song_id")
}

func renumber(ctx context.Context, setlist *models.Setlist, ids []int64) error {
	for i, id := range ids {
		_, err := db.Table("setlist_song").
			WhereEq("setlist_id", setlist.ID).
			WhereEq("song_id", id).
			Update(ctx, db.Values{"position": i + 1})
		if err != nil {
			return err
		}
	}

	return touch(ctx, setlist)
}

func touch(ctx context.Context, setlist *models.Setlist) error {
	return model.Update(ctx, setlist, db.Values{"updated_at": date.Now(ctx)})
}
