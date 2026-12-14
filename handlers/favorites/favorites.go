package favorites

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	song, user, res := find(r)
	if res != nil {
		return res
	}

	_, err := db.Table("favorites").InsertOrIgnore(r, db.Values{
		"user_id":    user.ID,
		"song_id":    song.ID,
		"created_at": date.Now(r),
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	song, user, res := find(r)
	if res != nil {
		return res
	}

	if _, err := db.Table("favorites").WhereEq("user_id", user.ID).WhereEq("song_id", song.ID).Delete(r); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func find(r *web.Request) (*models.Song, *models.User, *web.Response) {
	song, err := model.FromRoute[models.Song](r, "song")
	if err != nil {
		return nil, nil, web.Fail(err)
	}

	user := models.CurrentUser(r)
	if !models.CanViewSong(user, &song) {
		return nil, nil, web.Abort(404)
	}

	return &song, user, nil
}
