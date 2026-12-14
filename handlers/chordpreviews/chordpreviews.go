// Package chordpreviews は投稿フォームのプレビューと「コード上段形式を変換」。パーサはサーバー側にだけある...
package chordpreviews

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/support/chordpro"
)

type Preview struct {
	Body    string `json:"body"`
	Convert bool   `json:"convert"`
}

func (f *Preview) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Max(30000)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Preview]()
	if err != nil {
		return web.Fail(err)
	}

	body := form.Body
	if form.Convert {
		body = chordpro.FromChordsOverLyrics(body)
	}

	return web.JSON(map[string]any{"body": body, "blocks": chordpro.Parse(body)})
}
