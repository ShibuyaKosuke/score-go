// Package middleware はアプリ独自のミドルウェア...
package middleware

import "go.laravel.com/web"

// NoIndex は検索エンジンに載せない。robots.txt は巡回を断るだけで、よそからリンクされた URL は
// 検索結果に出ることがあるので、ページを取得されたときのためにヘッダーでも断る...
type NoIndex struct{}

func (NoIndex) Handle(r *web.Request, next web.Next) *web.Response {
	res := next(r)
	res.Header.Set("X-Robots-Tag", "noindex, nofollow")

	return res
}
