package artistsuggestions

import (
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Query struct {
	Q string `json:"q"`
}

func Index(r *web.Request) *web.Response {
	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}

	if query.Q == "" {
		return web.JSON([]string{})
	}

	prefix := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(query.Q) + "%"
	names, err := model.Query[models.Artist]().WhereLike("name", prefix, false).OrderBy("name").Limit(8).Pluck[string](r, "name")
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(names)
}
