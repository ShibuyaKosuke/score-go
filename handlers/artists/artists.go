package artists

import (
	"net/url"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Q    string `json:"q"`
	Sort string `json:"sort"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	keyword := strings.TrimSpace(filters.Q)
	like := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(keyword) + "%"

	artists, err := model.Query[models.Artist]().
		WhereHas("songs", models.PublishedSongs).
		WithCountQuery("songs", models.PublishedSongs).
		When(keyword != "", func(q *model.Builder[models.Artist]) *model.Builder[models.Artist] {
			return q.WhereGroup(func(q *model.Builder[models.Artist]) *model.Builder[models.Artist] {
				return q.WhereLike("name", like, false).OrWhereLike("name_kana", like, false)
			})
		}).
		OrderByRaw("coalesce(name_kana, name)").
		OrderBy("id").
		Paginate(r, r.Page(60))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("artists/Index", inertia.Props{
		"artists": artists.Appends(url.Values{"q": {filters.Q}}),
		"filters": filters,
	})
}

func Show(r *web.Request) *web.Response {
	artist, err := model.FromRoute[models.Artist](r, "artist")
	if err != nil {
		return web.Fail(err)
	}

	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Related[models.Song](&artist, "songs").Scope(models.PublishedSongs)
	if filters.Sort == "title" {
		query = query.OrderByRaw("coalesce(title_kana, title)")
	} else {
		query = query.OrderByDesc("views")
	}

	songs, err := query.OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("artists/Show", inertia.Props{
		"artist": artist,
		"songs":  songs,
		"sort":   filters.Sort,
	})
}
