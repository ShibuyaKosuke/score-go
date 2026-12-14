// Package analysisretries は失敗した解析を、残してある音声でやり直す...
package analysisretries

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	analysis, err := model.Query[models.AudioAnalysis]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "analysis")
	if err != nil {
		return web.Fail(err)
	}

	if _, err := actions.RetryAnalysis(r, &analysis); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
