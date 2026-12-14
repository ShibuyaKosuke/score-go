package models

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/model"
)

// PHP 版の database 通知と同じ値で書く。移行したデータもそのまま読めるように...
const (
	UserMorphType             = `App\Models\User`
	AudioAnalysisFinishedType = `App\Notifications\AudioAnalysisFinished`
)

// NotificationData は通知の中身（PHP 版 AudioAnalysisFinished::toArray と同じ形）...
type NotificationData struct {
	AnalysisID int64  `json:"analysis_id"`
	Status     string `json:"status"`
	Message    string `json:"message"`
	URL        string `json:"url"`
}

type Notification struct {
	ID             string     `json:"id" db:",uuid"`
	Type           string     `json:"type"`
	NotifiableType string     `json:"-"`
	NotifiableID   int64      `json:"-"`
	Data           string     `json:"-"`
	ReadAt         *time.Time `json:"read_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (n Notification) Payload() NotificationData {
	var data NotificationData
	_ = json.Unmarshal([]byte(n.Data), &data)

	return data
}

// NotificationView はナビの🔔に並べる 1 件...
type NotificationView struct {
	ID        string    `json:"id"`
	Message   string    `json:"message"`
	Status    string    `json:"status"`
	URL       string    `json:"url"`
	Read      bool      `json:"read"`
	CreatedAt time.Time `json:"created_at"`
}

func UserNotifications(userID int64) *model.Builder[Notification] {
	return model.Query[Notification]().
		WhereEq("notifiable_type", UserMorphType).
		WhereEq("notifiable_id", userID)
}

// RecentNotifications は新しい順の 10 件...
func RecentNotifications(ctx context.Context, userID int64) ([]NotificationView, error) {
	notifications, err := UserNotifications(userID).Latest("created_at").Limit(10).Get(ctx)
	if err != nil {
		return nil, err
	}

	views := make([]NotificationView, 0, len(notifications))
	for _, n := range notifications {
		data := n.Payload()
		views = append(views, NotificationView{
			ID:        n.ID,
			Message:   data.Message,
			Status:    data.Status,
			URL:       data.URL,
			Read:      n.ReadAt != nil,
			CreatedAt: n.CreatedAt,
		})
	}

	return views, nil
}
