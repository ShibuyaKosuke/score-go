// Package notifications はナビの🔔の操作（開く・すべて既読）...
package notifications

import (
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Read は通知を既読にして、その先（できた下書きなど）を開く...
func Read(r *web.Request) *web.Response {
	notification, err := models.UserNotifications(models.CurrentUser(r).ID).FromRoute(r, "notification")
	if err != nil {
		return web.Fail(err)
	}

	if notification.ReadAt == nil {
		if err := model.Update(r, &notification, db.Values{"read_at": date.Now(r)}); err != nil {
			return web.Fail(err)
		}
	}

	url := notification.Payload().URL
	if url == "" {
		url = "/dashboard"
	}

	return web.Redirect(url)
}

func ReadAll(r *web.Request) *web.Response {
	_, err := models.UserNotifications(models.CurrentUser(r).ID).WhereNull("read_at").Update(r, db.Values{"read_at": date.Now(r)})
	if err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
