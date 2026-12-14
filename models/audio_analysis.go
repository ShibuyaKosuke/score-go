package models

import (
	"fmt"
	"time"

	"go.laravel.com/db"
)

type AnalysisStatus string

const (
	Pending    AnalysisStatus = "pending"
	Processing AnalysisStatus = "processing"
	Done       AnalysisStatus = "done"
	Failed     AnalysisStatus = "failed"
)

const (
	// MaxAnalysisRetries は失敗した解析をやり直せる回数（1 日の上限には数えない）...
	MaxAnalysisRetries = 3
	// UnknownArtist はタグにアーティスト名が無い音声から下書きを作るときのアーティスト...
	UnknownArtist = "不明なアーティスト"
)

// AnalysisResult は解析サーバーが返す結果...
type AnalysisResult struct {
	Key      *string  `json:"key"`
	BPM      *float64 `json:"bpm"`
	Body     string   `json:"body"`
	Title    *string  `json:"title"`
	Artist   *string  `json:"artist"`
	Duration *float64 `json:"duration,omitempty"`
}

// AudioAnalysis は音声からのコード解析 1 件。音声は解析に成功すれば消し、記録も 1 日で消す。
// サーバー側の都合で失敗したときは、再解析できるよう音声を残す（記録と一緒に 1 日で消える）...
type AudioAnalysis struct {
	ID           int64                    `json:"id"`
	UserID       int64                    `json:"user_id"`
	CreateDraft  bool                     `json:"create_draft"`
	SongID       *int64                   `json:"song_id"`
	Status       AnalysisStatus           `json:"status"`
	Retries      int                      `json:"retries" db:",default"`
	OriginalName string                   `json:"original_name"`
	Path         *string                  `json:"-"`
	Result       *db.JSON[AnalysisResult] `json:"result"`
	Error        *string                  `json:"error"`
	StartedAt    *time.Time               `json:"started_at"`
	FinishedAt   *time.Time               `json:"finished_at"`
	CreatedAt    time.Time                `json:"created_at"`
	UpdatedAt    time.Time                `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
	Song *Song `json:"song,omitzero" model:"belongs_to"`
}

func (AudioAnalysis) TableName() string {
	return "audio_analyses"
}

func (a AudioAnalysis) CanRetry() bool {
	return a.Status == Failed && a.Path != nil && a.Retries < MaxAnalysisRetries
}

func (a AudioAnalysis) IsFinished() bool {
	return a.Status == Done || a.Status == Failed
}

// DurationLabel は「1分23秒」のような解析時間。順番待ちの時間は含めない...
func (a AudioAnalysis) DurationLabel() *string {
	if a.StartedAt == nil || a.FinishedAt == nil {
		return nil
	}

	label := FormatSeconds(int(max(0, a.FinishedAt.Sub(*a.StartedAt).Seconds())))

	return &label
}

func FormatSeconds(seconds int) string {
	if seconds < 60 {
		return fmt.Sprintf("%d秒", seconds)
	}

	return fmt.Sprintf("%d分%d秒", seconds/60, seconds%60)
}

// AnalysisView は画面に出す解析 1 件。計算した値も一緒に渡す...
type AnalysisView struct {
	AudioAnalysis
	CanRetry      bool    `json:"can_retry"`
	Finished      bool    `json:"finished"`
	DurationLabel *string `json:"duration_label"`
}

func ViewAnalyses(analyses []AudioAnalysis) []AnalysisView {
	views := make([]AnalysisView, 0, len(analyses))
	for _, a := range analyses {
		views = append(views, AnalysisView{AudioAnalysis: a, CanRetry: a.CanRetry(), Finished: a.IsFinished(), DurationLabel: a.DurationLabel()})
	}

	return views
}
