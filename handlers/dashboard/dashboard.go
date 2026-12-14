// Package dashboard はマイページ。投稿した曲・音声解析の履歴・お気に入り...
package dashboard

import (
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	analyses, err := model.Query[models.AudioAnalysis]().With("song").WhereEq("user_id", user.ID).OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	mySongs, err := model.Query[models.Song]().With("artist").WhereEq("user_id", user.ID).Latest("updated_at").OrderByDesc("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	favorites, err := model.Related[models.Song](user, "favorite_songs").
		With("artist").
		Scope(models.PublishedSongs).
		OrderByDesc("favorites.created_at").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"analyses":  models.ViewAnalyses(analyses),
		"running":   slices.ContainsFunc(analyses, func(a models.AudioAnalysis) bool { return !a.IsFinished() }),
		"mySongs":   mySongs,
		"favorites": favorites,
	})
}
