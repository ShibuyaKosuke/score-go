package songviewsettings

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// UpdateSongViewSetting は曲ごとのキー・カポ（ログインユーザー単位）...
type UpdateSongViewSetting struct {
	Transpose int `json:"transpose"`
	Capo      int `json:"capo"`
}

func (f *UpdateSongViewSetting) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Transpose, rule.Present, rule.Between(-6, 5)),
		rule.Field(&f.Capo, rule.Present, rule.Between(0, 11)),
	)
}

func Update(r *web.Request) *web.Response {
	song, err := model.FromRoute[models.Song](r, "song")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if !models.CanViewSong(user, &song) {
		return web.Abort(404)
	}

	form, err := r.Validate[UpdateSongViewSetting]()
	if err != nil {
		return web.Fail(err)
	}

	key := db.Values{"user_id": user.ID, "song_id": song.ID}

	// 登録時の状態に戻したら保存しておく意味がないので消す...
	if form.Transpose == 0 && form.Capo == song.Capo {
		if _, err := model.Query[models.SongViewSetting]().WhereEq("user_id", user.ID).WhereEq("song_id", song.ID).Delete(r); err != nil {
			return web.Fail(err)
		}

		return web.NoContent()
	}

	if _, _, err := model.UpdateOrCreate[models.SongViewSetting](r, key, db.Values{"transpose": form.Transpose, "capo": form.Capo}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
