package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"go.laravel.com/broadcast"
	"go.laravel.com/broadcasttest"
	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/events"
	"app/handlers/fromaudio"
	"app/jobs"
	"app/models"
	"app/services"
	"app/tests"
)

func taggedMP3(t *testing.T, field string) webtest.File {
	t.Helper()

	content, err := os.ReadFile("../../support/audiotags/testdata/tagged.mp3")
	if err != nil {
		t.Fatal(err)
	}

	return webtest.File{Field: field, Name: "エリー.mp3", Content: content}
}

func TestUploadingAudioQueuesAnAnalysis(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(client)
	user := client.Create(factories.User)

	client.WithoutRedirects().Upload("/songs/from-audio", nil, taggedMP3(t, "audios[0]")).AssertRedirect("/login")

	client.ActingAs(&user).Get("/songs/from-audio").AssertOK().AssertInertia("songs/FromAudio").AssertProp("maxFiles", 5)

	client.ActingAs(&user).From("/songs/from-audio").
		Upload("/songs/from-audio", url.Values{"check": {"1"}}, taggedMP3(t, "audios[0]")).
		AssertRedirectBackWithoutErrors()

	analysis, err := model.Query[models.AudioAnalysis]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if analysis.Status != models.Pending || !analysis.CreateDraft || analysis.OriginalName != "エリー.mp3" || analysis.Path == nil {
		t.Fatalf("analysis = %+v", analysis)
	}
	client.Disk("local").AssertExists(*analysis.Path)
	queued.AssertPushed(func(job queuetest.Job[jobs.AnalyzeAudio]) bool { return job.Job.AnalysisID == analysis.ID })
}

func TestAudioUploadsAreValidated(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/songs/from-audio").Upload("/songs/from-audio", nil).
		AssertInvalidMessage("audios", "音声ファイルを選んでください。")

	client.ActingAs(&user).From("/songs/from-audio").
		Upload("/songs/from-audio", nil, webtest.FakeFile("audios[0]", "notes.txt", 1)).
		AssertInvalidMessage("audios.0", "mp3・m4a・wav などの音声ファイルを選んでください。")

	var six []webtest.File
	for i := range 6 {
		six = append(six, webtest.FakeFile(fmt.Sprintf("audios[%d]", i), fmt.Sprintf("%d.mp3", i), 1))
	}
	client.ActingAs(&user).From("/songs/from-audio").Upload("/songs/from-audio", nil, six...).
		AssertInvalidMessage("audios", "一度に 5 ファイルまで")

	client.AssertDatabaseEmpty("audio_analyses")
	queued.AssertNothingPushed()
}

func TestUploadingAudioOfAKnownSongAsksFirst(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(client)
	user := client.Create(factories.User)
	artist := client.Create(factories.Artist, func(a *models.Artist) { a.Name = "サザンオールスターズ" })
	existing := client.Create(factories.Song.For("user", user).For("artist", artist), func(s *models.Song) { s.Title = "いとしのエリー" })

	client.ActingAs(&user).From("/songs/from-audio").
		Upload("/songs/from-audio", url.Values{"check": {"1"}}, taggedMP3(t, "audios[0]")).
		AssertRedirectBack().
		AssertSessionWhere("inertia.flash_data.duplicates", func(raw string) bool {
			var d []fromaudio.Duplicate
			if err := json.Unmarshal([]byte(raw), &d); err != nil {
				return false
			}
			return len(d) == 1 && d[0].Name == "エリー.mp3" && d[0].Songs[0].ID == existing.ID && d[0].Songs[0].Published
		})
	client.AssertDatabaseEmpty("audio_analyses")
	queued.AssertNothingPushed()

	// ダイアログで「すべて作る」を選ぶと確認なしで送り直す...
	client.ActingAs(&user).From("/songs/from-audio").
		Upload("/songs/from-audio", url.Values{"check": {"0"}}, taggedMP3(t, "audios[0]")).
		AssertRedirectBackWithoutErrors()
	queued.AssertPushedTimes[jobs.AnalyzeAudio](1)
}

func TestOtherPeoplesDraftsAreNotDuplicates(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(client)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	artist := client.Create(factories.Artist, func(a *models.Artist) { a.Name = "サザンオールスターズ" })
	client.Create(factories.Song.For("user", other).For("artist", artist).State(factories.Draft), func(s *models.Song) { s.Title = "いとしのエリー" })

	client.ActingAs(&user).From("/songs/from-audio").
		Upload("/songs/from-audio", url.Values{"check": {"1"}}, taggedMP3(t, "audios[0]")).
		AssertRedirectBackWithoutErrors()
	queued.AssertPushedTimes[jobs.AnalyzeAudio](1)
}

func TestAudioAnalysisHasADailyLimit(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(client)
	services.From(client.Context()).Analyzer.DailyLimit = 1
	user := client.Create(factories.User)
	createAnalysis(t, client, user.ID, models.Done, nil)

	client.ActingAs(&user).From("/songs/from-audio").
		Upload("/songs/from-audio", nil, taggedMP3(t, "audios[0]")).
		AssertInvalidMessage("audios", "音声の解析は 1 日 1 回までです。")
	queued.AssertNothingPushed()

	// 1 日たてば、また受け付ける...
	client.Travel(25 * time.Hour)
	client.ActingAs(&user).From("/songs/from-audio").
		Upload("/songs/from-audio", nil, taggedMP3(t, "audios[0]")).
		AssertRedirectBackWithoutErrors()
	queued.AssertPushedTimes[jobs.AnalyzeAudio](1)
}

func TestASuccessfulAnalysisCreatesADraftAndNotifies(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	broadcasts := broadcasttest.New(client)
	analyzer := httpclienttest.New(client).Respond("*/analyze", httpclienttest.JSON(map[string]any{
		"key": "D#m", "bpm": 98.6, "body": "[D#m]歌[B]詞", "title": "解析曲", "artist": "解析バンド",
	}))
	user := client.Create(factories.User)
	analysis := createAnalysis(t, client, user.ID, models.Pending, ptr("audio-analyses/song.mp3"))

	client.Attempt(jobs.AnalyzeAudio{AnalysisID: analysis.ID}).AssertSucceeded()

	analyzer.AssertSentCount(1)
	done := reload[models.AudioAnalysis](t, client, analysis.ID)
	if done.Status != models.Done || done.Path != nil || done.SongID == nil || done.StartedAt == nil || done.FinishedAt == nil {
		t.Fatalf("analysis = %+v", done)
	}
	client.Disk("local").AssertMissing("audio-analyses/song.mp3")

	song, err := model.Query[models.Song]().With("artist").WhereEq("id", *done.SongID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if song.Published() || song.Title != "解析曲" || song.Artist.Name != "解析バンド" || *song.OriginalKey != "Ebm" || *song.BPM != 98 ||
		!strings.HasPrefix(song.Body, "{c:自動解析（要確認）}\n[D#m]") || song.UserID != user.ID {
		t.Errorf("draft = %+v", song)
	}
	client.AssertDatabaseHas("song_revisions", db.Values{"song_id": song.ID, "number": 1})

	client.AssertDatabaseHas("notifications", db.Values{"notifiable_id": user.ID, "notifiable_type": models.UserMorphType})
	client.ActingAs(&user).Get("/dashboard").
		AssertProp("notifications.0.message", "「解析曲」の下書きができました").
		AssertProp("notifications.0.url", songPath(song))

	broadcasts.AssertBroadcasted(func(e events.NotificationCreated, b broadcasttest.Broadcast) bool {
		return e.UserID == user.ID && b.Channels[0] == broadcast.Private(fmt.Sprintf("users.%d", user.ID))
	})
}

func TestAnalysesWithoutTagsUseTheFileName(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	broadcasttest.New(client)
	httpclienttest.New(client).Respond("*/analyze", httpclienttest.JSON(map[string]any{"key": nil, "bpm": nil, "body": "[C]"}))
	user := client.Create(factories.User)
	analysis := createAnalysis(t, client, user.ID, models.Pending, ptr("audio-analyses/a.mp3"))

	client.Attempt(jobs.AnalyzeAudio{AnalysisID: analysis.ID}).AssertSucceeded()

	done := reload[models.AudioAnalysis](t, client, analysis.ID)
	song, err := model.Query[models.Song]().With("artist").WhereEq("id", *done.SongID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if song.Title != "録音" || song.Artist.Name != models.UnknownArtist || song.OriginalKey != nil || song.BPM != nil {
		t.Errorf("draft = %+v", song)
	}
}

func TestUnreadableAudioFailsAndIsDeleted(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	broadcasttest.New(client)
	httpclienttest.New(client).Respond("*/analyze", httpclienttest.JSON(map[string]any{"detail": "音声として読めませんでした。"}).WithStatus(422))
	user := client.Create(factories.User)
	analysis := createAnalysis(t, client, user.ID, models.Pending, ptr("audio-analyses/bad.mp3"))

	client.Attempt(jobs.AnalyzeAudio{AnalysisID: analysis.ID}).AssertSucceeded()

	failed := reload[models.AudioAnalysis](t, client, analysis.ID)
	if failed.Status != models.Failed || failed.Error == nil || *failed.Error != "音声として読めませんでした。" || failed.Path != nil || failed.CanRetry() {
		t.Errorf("analysis = %+v", failed)
	}
	client.Disk("local").AssertMissing("audio-analyses/bad.mp3")
	client.AssertDatabaseEmpty("songs")
	client.ActingAs(&user).Get("/dashboard").AssertProp("notifications.0.message", "「録音.mp3」の解析に失敗しました")
}

func TestServerErrorsKeepTheAudioForARetry(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	broadcasttest.New(client)
	httpclienttest.New(client).Respond("*/analyze", httpclienttest.Status(500))
	user := client.Create(factories.User)
	analysis := createAnalysis(t, client, user.ID, models.Pending, ptr("audio-analyses/keep.mp3"))

	client.Attempt(jobs.AnalyzeAudio{AnalysisID: analysis.ID}).AssertSucceeded()

	failed := reload[models.AudioAnalysis](t, client, analysis.ID)
	if failed.Status != models.Failed || failed.Path == nil || !failed.CanRetry() {
		t.Errorf("analysis = %+v", failed)
	}
	client.Disk("local").AssertExists("audio-analyses/keep.mp3")
}

func TestUnreachableAnalyzerFailsWithARetry(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	broadcasttest.New(client)
	httpclienttest.New(client).Respond("*/analyze", httpclienttest.FailedConnection())
	user := client.Create(factories.User)
	analysis := createAnalysis(t, client, user.ID, models.Pending, ptr("audio-analyses/keep.mp3"))

	client.Attempt(jobs.AnalyzeAudio{AnalysisID: analysis.ID}).AssertSucceeded()

	failed := reload[models.AudioAnalysis](t, client, analysis.ID)
	if failed.Error == nil || !strings.Contains(*failed.Error, "接続できませんでした") || !failed.CanRetry() {
		t.Errorf("analysis = %+v", failed)
	}
}

func TestFailedAnalysesCanBeRetriedByTheirOwner(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(client)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	analysis := createAnalysis(t, client, user.ID, models.Failed, ptr("audio-analyses/keep.mp3"))
	path := fmt.Sprintf("/audio-analyses/%d/retry", analysis.ID)

	client.ActingAs(&other).Post(path, nil).AssertNotFound()
	queued.AssertNothingPushed()

	client.ActingAs(&user).From("/dashboard").Post(path, nil).AssertRedirectBack()
	retried := reload[models.AudioAnalysis](t, client, analysis.ID)
	if retried.Status != models.Pending || retried.Retries != 1 || retried.Error != nil {
		t.Errorf("analysis = %+v", retried)
	}
	queued.AssertPushed(func(job queuetest.Job[jobs.AnalyzeAudio]) bool { return job.Job.AnalysisID == analysis.ID })

	// 解析待ちの間はもう一度押しても積まない...
	client.ActingAs(&user).From("/dashboard").Post(path, nil).AssertRedirectBack()
	queued.AssertPushedTimes[jobs.AnalyzeAudio](1)
}

func TestRetriesAreLimited(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	queued := queuetest.New(client)
	user := client.Create(factories.User)
	analysis := createAnalysis(t, client, user.ID, models.Failed, ptr("audio-analyses/keep.mp3"), func(a *models.AudioAnalysis) {
		a.Retries = models.MaxAnalysisRetries
	})

	client.ActingAs(&user).From("/dashboard").Post(fmt.Sprintf("/audio-analyses/%d/retry", analysis.ID), nil).AssertRedirectBack()
	queued.AssertNothingPushed()
}

func TestOldAnalysesArePrunedWithTheirAudio(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	old := createAnalysis(t, client, user.ID, models.Failed, ptr("audio-analyses/old.mp3"))
	client.Travel(23 * time.Hour)
	recent := createAnalysis(t, client, user.ID, models.Failed, ptr("audio-analyses/recent.mp3"))
	client.Travel(2 * time.Hour)

	if err := actions.PruneAnalyses(client.Context()); err != nil {
		t.Fatal(err)
	}

	client.AssertModelMissing(&old)
	client.AssertModelExists(&recent)
	client.Disk("local").AssertMissing("audio-analyses/old.mp3").AssertExists("audio-analyses/recent.mp3")
}

func TestDashboardAndAdminListAnalyses(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	user := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))
	createAnalysis(t, client, user.ID, models.Failed, ptr("audio-analyses/keep.mp3"))

	client.ActingAs(&user).Get("/dashboard").AssertProp("analyses.0.can_retry", true).AssertProp("running", false)
	client.ActingAs(&user).Get("/songs/from-audio").AssertProp("analyses.0.original_name", "録音.mp3")
	client.ActingAs(&admin).Get("/admin?tab=analyses").AssertProp("analyses.0.user.name", user.Name).
		AssertPropMissing("analyses.0.user.email")
	client.ActingAs(&admin).Get("/admin").AssertProp("analysisStats.2.value", "1 件")
}

func createAnalysis(t *testing.T, client *laraveltest.Client, userID int64, status models.AnalysisStatus, path *string, overrides ...func(*models.AudioAnalysis)) models.AudioAnalysis {
	t.Helper()

	if path != nil {
		if err := storage.Use("local").Put(client.Context(), *path, []byte("ID3 fake audio")); err != nil {
			t.Fatal(err)
		}
	}

	analysis := models.AudioAnalysis{UserID: userID, CreateDraft: true, Status: status, OriginalName: "録音.mp3", Path: path}
	if status == models.Failed {
		analysis.Error = ptr("解析中にエラーが発生しました。")
	}
	for _, override := range overrides {
		override(&analysis)
	}
	if err := model.Create(client.Context(), &analysis); err != nil {
		t.Fatal(err)
	}

	return analysis
}
