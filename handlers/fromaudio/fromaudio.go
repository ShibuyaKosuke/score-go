// Package fromaudio は「音声から下書きを作る」。音声を解析ジョブに回し、終わるとジョブ側で下書きを作る...
package fromaudio

import (
	"fmt"
	"slices"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
	"app/support/audiotags"
)

const (
	// MaxFiles は一度に選べるファイル数...
	MaxFiles = 5
	// MaxFileKB は 1 ファイルの上限（30MB）...
	MaxFileKB = 30 * 1024
	// UploadLimit はルートで受け付けるリクエスト全体の大きさ...
	UploadLimit = (MaxFiles*MaxFileKB + 1024) << 10
)

var audioExtensions = []string{"mp3", "m4a", "mp4", "aac", "wav", "flac", "ogg", "oga"}

// Analyze は選ばれた音声。Check なら、すでに同じ楽曲がある音声を先に確かめる（ダイアログで選んでもらう）...
type Analyze struct {
	Audios []*web.Upload `json:"audios"`
	Check  bool          `json:"check"`
}

func (f *Analyze) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Audios,
			rule.Required.Message("音声ファイルを選んでください。"),
			rule.Max(MaxFiles).Message(fmt.Sprintf("音声ファイルは一度に %d ファイルまでです。", MaxFiles)),
			rule.Each(
				rule.File.Message("音声ファイルを選んでください。"),
				rule.Max(MaxFileKB).Message("音声ファイルは 30MB までです。"),
				rule.Extensions(audioExtensions...).Message("mp3・m4a・wav などの音声ファイルを選んでください。"),
			),
		),
	)
}

type DuplicateSong struct {
	ID        int64  `json:"id"`
	Title     string `json:"title"`
	Artist    string `json:"artist"`
	Published bool   `json:"published"`
}

type Duplicate struct {
	Index int             `json:"index"`
	Name  string          `json:"name"`
	Songs []DuplicateSong `json:"songs"`
}

func Show(r *web.Request) *web.Response {
	analyses, err := model.Query[models.AudioAnalysis]().
		With("song").
		WhereEq("user_id", models.CurrentUser(r).ID).
		WhereEq("create_draft", true).
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("songs/FromAudio", inertia.Props{
		"analyses":   models.ViewAnalyses(analyses),
		"running":    slices.ContainsFunc(analyses, func(a models.AudioAnalysis) bool { return !a.IsFinished() }),
		"maxFiles":   MaxFiles,
		"dailyLimit": services.From(r).Analyzer.DailyLimit,
		"unknown":    models.UnknownArtist,
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Analyze]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	if form.Check {
		duplicates, err := findDuplicates(r, user, form.Audios)
		if err != nil {
			return web.Fail(err)
		}
		// 音声はブラウザに残っているので、選んでもらったあと必要な分だけ送り直してもらう...
		if len(duplicates) > 0 {
			inertia.Flash(r, "duplicates", duplicates)

			return web.Back()
		}
	}

	for _, audio := range form.Audios {
		_, err := actions.StartAnalysis(r, user, audio, true)
		if err == actions.ErrDailyLimit {
			return web.Invalid("audios", fmt.Sprintf("音声の解析は 1 日 %d 回までです。「%s」以降は受け付けていません。", services.From(r).Analyzer.DailyLimit, audio.Name))
		}
		if err != nil {
			return web.Fail(err)
		}
	}

	return web.Back()
}

func findDuplicates(r *web.Request, user *models.User, audios []*web.Upload) ([]Duplicate, error) {
	duplicates := []Duplicate{}

	for i, audio := range audios {
		tags, err := audiotags.Read(audio.Path(), audio.Name)
		if err != nil {
			return nil, err
		}

		songs, err := models.SameSongs(r, tags.Title, tags.Artist, user)
		if err != nil {
			return nil, err
		}
		if len(songs) == 0 {
			continue
		}

		duplicate := Duplicate{Index: i, Name: audio.Name}
		for _, song := range songs {
			duplicate.Songs = append(duplicate.Songs, DuplicateSong{
				ID:        song.ID,
				Title:     song.Title,
				Artist:    song.Artist.Name,
				Published: song.Published(),
			})
		}
		duplicates = append(duplicates, duplicate)
	}

	return duplicates, nil
}
