package jobs

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/storage"

	"app/actions"
	"app/models"
	"app/services"
)

// analyzeTimeout は解析サーバーが 1 曲にかけられる時間。数十秒〜数分かかる...
const analyzeTimeout = 10 * time.Minute

// AnalyzeAudio はアップロードされた音声を解析サーバー（analyzer/）に送り、結果を保存する。
// 成功したとき・音声として読めなかったとき（422）は音声ファイルを消す。
// それ以外（サーバーのエラー・接続できない・時間切れ）は再解析できるよう残す...
type AnalyzeAudio struct {
	AnalysisID int64 `json:"analysis_id"`
}

func (AnalyzeAudio) JobOptions() queue.Options {
	return queue.Options{Tries: 1, Timeout: analyzeTimeout + time.Minute}
}

func (j AnalyzeAudio) Handle(ctx context.Context) error {
	analysis, err := model.Find[models.AudioAnalysis](ctx, j.AnalysisID)
	if errors.Is(err, sql.ErrNoRows) {
		return queue.Delete()
	}
	if err != nil {
		return err
	}
	if analysis.Path == nil {
		return queue.Delete()
	}

	if err := model.Update(ctx, &analysis, db.Values{"status": models.Processing, "started_at": date.Now(ctx)}); err != nil {
		return err
	}

	// 1 ファイル 30MB までなので、読み込んでそのまま送る...
	audio, err := storage.Use("local").Get(ctx, *analysis.Path)
	if err != nil {
		return err
	}

	url := strings.TrimRight(services.From(ctx).Analyzer.URL, "/") + "/analyze"
	res, err := httpclient.Timeout(analyzeTimeout).
		Attach("file", httpclient.AttachData(audio, analysis.OriginalName)).
		Post(ctx, url)

	var connection *httpclient.ConnectionError
	switch {
	case errors.As(err, &connection) && connection.Timeout():
		err = finish(ctx, &analysis, models.Failed, db.Values{"error": "解析に時間がかかりすぎたため中断しました。"})
	case err != nil:
		err = finish(ctx, &analysis, models.Failed, db.Values{"error": "解析サーバーに接続できませんでした。時間をおいて再解析してください。"})
	case res.Successful():
		err = succeed(ctx, &analysis, res)
	case res.Status == http.StatusUnprocessableEntity:
		err = unreadable(ctx, &analysis, res)
	default:
		err = finish(ctx, &analysis, models.Failed, db.Values{"error": "解析中にエラーが発生しました。時間をおいて再解析してください。"})
	}
	if err != nil {
		return err
	}

	actions.NotifyAnalysisFinished(ctx, &analysis)

	return nil
}

// Failed はジョブ自体が落ちたとき（時間切れ等）。音声は再解析できるよう残す...
func (j AnalyzeAudio) Failed(ctx context.Context, _ error) error {
	analysis, err := model.Find[models.AudioAnalysis](ctx, j.AnalysisID)
	if err != nil || analysis.IsFinished() {
		return nil
	}

	if err := finish(ctx, &analysis, models.Failed, db.Values{"error": "解析に時間がかかりすぎたため中断しました。"}); err != nil {
		return err
	}
	actions.NotifyAnalysisFinished(ctx, &analysis)

	return nil
}

func succeed(ctx context.Context, analysis *models.AudioAnalysis, res *httpclient.Response) error {
	result, err := res.JSON[models.AnalysisResult]()
	if err != nil {
		return finish(ctx, analysis, models.Failed, db.Values{"error": "解析中にエラーが発生しました。時間をおいて再解析してください。"})
	}

	if err := finish(ctx, analysis, models.Done, db.Values{"result": db.NewJSON(result)}); err != nil {
		return err
	}
	stored := db.NewJSON(result)
	analysis.Result = &stored

	if err := actions.DeleteAudio(ctx, analysis); err != nil {
		return err
	}

	if analysis.CreateDraft {
		if _, err := actions.CreateDraftSong(ctx, analysis); err != nil {
			return err
		}
	}

	return nil
}

// unreadable は音声として読めなかったとき。やり直しても同じなので音声は消す...
func unreadable(ctx context.Context, analysis *models.AudioAnalysis, res *httpclient.Response) error {
	detail := "音声を読み取れませんでした。"
	if body, err := res.JSON[struct {
		Detail string `json:"detail"`
	}](); err == nil && body.Detail != "" {
		detail = body.Detail
	}

	if err := finish(ctx, analysis, models.Failed, db.Values{"error": detail}); err != nil {
		return err
	}

	return actions.DeleteAudio(ctx, analysis)
}

func finish(ctx context.Context, analysis *models.AudioAnalysis, status models.AnalysisStatus, values db.Values) error {
	values["status"] = status
	values["finished_at"] = date.Now(ctx)

	return model.Update(ctx, analysis, values)
}

func init() {
	actions.AnalyzeAudioJob = func(id int64) any { return AnalyzeAudio{AnalysisID: id} }
}
