package routes

import (
	"strconv"

	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	// 自分宛ての通知だけ購読できる...
	channel.Private("users.{user}", func(r *web.Request, user *models.User) (bool, error) {
		return r.PathValue("user") == strconv.FormatInt(user.ID, 10), nil
	})
}
