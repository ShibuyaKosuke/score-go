package actions

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

// NotifyAnalysisFinished は解析した本人に、終わったことを知らせる（ナビの🔔とリアルタイム通知）。
// 通知は DB に先に残すので、Reverb に届かなくても🔔には出る。解析自体は失敗にしない...
func NotifyAnalysisFinished(ctx context.Context, analysis *models.AudioAnalysis) {
	if err := notifyAnalysisFinished(ctx, analysis); err != nil {
		slog.ErrorContext(ctx, "audio analysis notification failed", "analysis", analysis.ID, "error", err)
	}
}

func notifyAnalysisFinished(ctx context.Context, analysis *models.AudioAnalysis) error {
	data := models.NotificationData{AnalysisID: analysis.ID, Status: string(analysis.Status), URL: "/songs/from-audio"}

	var song *models.Song
	if analysis.SongID != nil {
		found, err := model.Find[models.Song](ctx, *analysis.SongID)
		if err == nil {
			song = &found
		}
	}

	switch {
	case analysis.Status == models.Failed:
		data.Message = fmt.Sprintf("「%s」の解析に失敗しました", analysis.OriginalName)
	case song != nil:
		data.Message = fmt.Sprintf("「%s」の下書きができました", song.Title)
	default:
		data.Message = fmt.Sprintf("「%s」の解析が終わりました", analysis.OriginalName)
	}
	if song != nil {
		data.URL = fmt.Sprintf("/songs/%d", song.ID)
	}

	payload, err := json.Marshal(data)
	if err != nil {
		return err
	}

	notification := models.Notification{
		Type:           models.AudioAnalysisFinishedType,
		NotifiableType: models.UserMorphType,
		NotifiableID:   analysis.UserID,
		Data:           string(payload),
	}
	if err := model.Create(ctx, &notification); err != nil {
		return err
	}

	return event.Dispatch(ctx, events.NotificationCreated{UserID: analysis.UserID, Message: data.Message})
}
