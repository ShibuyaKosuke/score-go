// Package revisionrestores は過去の版に戻す操作。戻したことも新しい版として残る...
package revisionrestores

import (
	"fmt"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	song, err := model.FromRoute[models.Song](r, "song")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateSong(&song)); err != nil {
		return web.Fail(err)
	}

	revision, err := model.Query[models.SongRevision]().WhereEq("song_id", song.ID).FromRoute(r, "revision")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RestoreRevision(r, &song, &revision, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", fmt.Sprintf("第 %d 版の内容に戻しました。", revision.Number))

	return web.RedirectRoute("songs.show", "song", song.ID)
}
