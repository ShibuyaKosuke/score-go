package ranking

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	songs, err := model.Query[models.Song]().
		Scope(models.PublishedSongs).
		With("artist").
		OrderByDesc("views").
		OrderBy("id").
		Paginate(r, r.Page(50))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Ranking", inertia.Props{"songs": songs})
}
