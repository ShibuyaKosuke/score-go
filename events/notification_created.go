package events

import (
	"fmt"

	"go.laravel.com/broadcast"
)

// NotificationCreated は本人に通知が増えたこと。開いている画面の🔔（live prop）を読み直させる...
type NotificationCreated struct {
	UserID  int64  `json:"-"`
	Message string `json:"message"`
}

func (e NotificationCreated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Private(fmt.Sprintf("users.%d", e.UserID))}
}

// BroadcastNow はキューに積まずにすぐ送る。解析と同じキューに並ぶと、後ろの解析が終わるまで届かないため...
func (NotificationCreated) BroadcastNow() bool {
	return true
}
