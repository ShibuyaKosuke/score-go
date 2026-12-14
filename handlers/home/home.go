package home

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	latest, err := model.Query[models.Song]().Scope(models.PublishedSongs).With("artist").Latest("created_at").OrderByDesc("id").Limit(10).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	popular, err := model.Query[models.Song]().Scope(models.PublishedSongs).With("artist").OrderByDesc("views").Limit(10).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	songCount, err := model.Query[models.Song]().Scope(models.PublishedSongs).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	artistCount, err := model.Query[models.Artist]().
		WhereHas("songs", models.PublishedSongs).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Home", inertia.Props{
		"latest":      latest,
		"popular":     popular,
		"songCount":   songCount,
		"artistCount": artistCount,
	})
}
