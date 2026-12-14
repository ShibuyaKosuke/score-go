package songs

import (
	"net/url"
	"regexp"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Filters struct {
	Q    string `json:"q"`
	Sort string `json:"sort"`
}

var blank = regexp.MustCompile(`[\s　]+`)

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	query := model.Query[models.Song]().
		Scope(models.PublishedSongs).
		Scope(models.Search(filters.Q)).
		With("artist")

	if filters.Sort == "new" {
		query = query.Latest("created_at").OrderByDesc("id")
	} else {
		query = query.OrderByDesc("views").Latest("created_at").OrderByDesc("id")
	}

	songs, err := query.Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("songs/Index", inertia.Props{
		"songs":   songs.Appends(url.Values{"q": {filters.Q}, "sort": {filters.Sort}}),
		"filters": filters,
		// 空白（全角も）だけの入力は検索していない扱い...
		"searched": blank.ReplaceAllString(filters.Q, "") != "",
	})
}
