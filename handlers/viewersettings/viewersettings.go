package viewersettings

import (
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// UpdateViewerSettings は譜面ページの表示状態（全曲共通）。送られた項目だけ書き換える...
type UpdateViewerSettings struct {
	FontSize     validation.Sometimes[int]  `json:"fontSize"`
	Speed        validation.Sometimes[int]  `json:"speed"`
	ShowDiagrams validation.Sometimes[bool] `json:"showDiagrams"`
}

func (f *UpdateViewerSettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.FontSize, rule.Between(12, 32)),
		rule.Field(&f.Speed, rule.Between(1, 10)),
		rule.Field(&f.ShowDiagrams),
	)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdateViewerSettings]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	settings := models.ViewerSettings{}
	if user.ViewerSettings != nil {
		settings = user.ViewerSettings.V
	}

	if v, ok := form.FontSize.Get(); ok {
		settings.FontSize = &v
	}
	if v, ok := form.Speed.Get(); ok {
		settings.Speed = &v
	}
	if v, ok := form.ShowDiagrams.Get(); ok {
		settings.ShowDiagrams = &v
	}

	if err := model.Update(r, user, db.Values{"viewer_settings": db.NewJSON(settings)}); err != nil {
		return web.Fail(err)
	}

	return web.NoContent()
}
