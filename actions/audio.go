package actions

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// AudioDir は解析待ちの音声を置く場所（local ディスク）...
const AudioDir = "audio-analyses"

// ErrDailyLimit は 1 日の解析回数を使い切ったとき...
var ErrDailyLimit = errors.New("audio analysis daily limit reached")

// AnalyzeAudioJob は解析ジョブを作る関数。jobs パッケージが actions を使うので、循環しないよう起動時に差し込む...
var AnalyzeAudioJob func(analysisID int64) any

// StartAnalysis は音声を保存して解析ジョブに回す。1 日の上限を超えていれば ErrDailyLimit...
func StartAnalysis(r *web.Request, user *models.User, upload *web.Upload, createDraft bool) (*models.AudioAnalysis, error) {
	// 解析の記録はちょうど 1 日残るので、直近 24 時間の件数がそのまま 1 日の利用回数になる（再解析は行が増えないので数えない）...
	used, err := model.Query[models.AudioAnalysis]().
		WhereEq("user_id", user.ID).
		WhereGt("created_at", date.Now(r).Add(-24*time.Hour)).
		Count(r)
	if err != nil {
		return nil, err
	}
	if int(used) >= services.From(r).Analyzer.DailyLimit {
		return nil, ErrDailyLimit
	}

	path, err := upload.Store(r, storage.Use("local"), AudioDir)
	if err != nil {
		return nil, err
	}

	analysis := models.AudioAnalysis{
		UserID:       user.ID,
		CreateDraft:  createDraft,
		Status:       models.Pending,
		OriginalName: upload.Name,
		Path:         &path,
	}
	if err := model.Create(r, &analysis); err != nil {
		return nil, err
	}

	if _, err := queue.Dispatch(r, AnalyzeAudioJob(analysis.ID)); err != nil {
		return nil, err
	}

	return &analysis, nil
}

// RetryAnalysis は失敗した解析を、残してある音声でやり直す。やり直せなければ false...
func RetryAnalysis(ctx context.Context, analysis *models.AudioAnalysis) (bool, error) {
	if !analysis.CanRetry() {
		return false, nil
	}

	// 状態を条件に入れて、二重に受け付けないようにする...
	updated, err := model.Query[models.AudioAnalysis]().
		WhereEq("id", analysis.ID).
		WhereEq("status", models.Failed).
		WhereNotNull("path").
		Update(ctx, db.Values{
			"status":      models.Pending,
			"retries":     analysis.Retries + 1,
			"error":       nil,
			"started_at":  nil,
			"finished_at": nil,
		})
	if err != nil || updated == 0 {
		return false, err
	}

	if _, err := queue.Dispatch(ctx, AnalyzeAudioJob(analysis.ID)); err != nil {
		return false, err
	}

	return true, nil
}

// CreateDraftSong は解析結果から下書き（非公開）のコード譜を作る...
func CreateDraftSong(ctx context.Context, analysis *models.AudioAnalysis) (*models.Song, error) {
	var result models.AnalysisResult
	if analysis.Result != nil {
		result = analysis.Result.V
	}

	title := trimmed(result.Title)
	if title == "" {
		title = strings.TrimSuffix(analysis.OriginalName, filepath.Ext(analysis.OriginalName))
	}
	if title == "" {
		title = "無題"
	}
	artistName := trimmed(result.Artist)
	if artistName == "" {
		artistName = models.UnknownArtist
	}

	var bpm *int
	if result.BPM != nil && *result.BPM != 0 {
		v := int(*result.BPM)
		bpm = &v
	}

	published := false
	song := models.Song{
		UserID:      analysis.UserID,
		Title:       truncate(title, 200),
		OriginalKey: normalizeKey(result.Key),
		BPM:         bpm,
		Body:        "{c:自動解析（要確認）}\n" + result.Body,
		IsPublished: &published,
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		artist, err := FindOrCreateArtist(ctx, truncate(artistName, 100), nil)
		if err != nil {
			return err
		}
		song.ArtistID = artist.ID

		if err := CreateSong(ctx, &song); err != nil {
			return err
		}

		return model.Update(ctx, analysis, db.Values{"song_id": song.ID})
	})
	if err != nil {
		return nil, err
	}

	return &song, nil
}

// DeleteAudio は解析が済んだ（または二度と使えない）音声を消す...
func DeleteAudio(ctx context.Context, analysis *models.AudioAnalysis) error {
	if analysis.Path == nil {
		return nil
	}
	if err := storage.Use("local").Delete(ctx, *analysis.Path); err != nil {
		return err
	}

	return model.Update(ctx, analysis, db.Values{"path": nil})
}

// PruneAnalyses は 1 日より前の解析の記録を、残っている音声と一緒に消す（下書きは残る）...
func PruneAnalyses(ctx context.Context) error {
	old, err := model.Query[models.AudioAnalysis]().WhereLt("created_at", date.Now(ctx).Add(-24*time.Hour)).Get(ctx)
	if err != nil {
		return err
	}

	for _, analysis := range old {
		if analysis.Path != nil {
			if err := storage.Use("local").Delete(ctx, *analysis.Path); err != nil {
				return err
			}
		}
		if err := model.Delete(ctx, &analysis); err != nil {
			return err
		}
	}

	return nil
}

func trimmed(s *string) string {
	if s == nil {
		return ""
	}

	return strings.TrimSpace(*s)
}

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}

	return string([]rune(s)[:n])
}

func normalizeKey(key *string) *string {
	if key == nil {
		return nil
	}

	return models.NormalizeKey(*key)
}
