package feature_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func songForm(title, artist, body string) url.Values {
	return url.Values{
		"title":        {title},
		"artist_name":  {artist},
		"original_key": {"G"},
		"capo":         {"2"},
		"bpm":          {"120"},
		"body":         {body},
		"is_published": {"1"},
	}
}

func TestSongIndexSearchesWithEveryWord(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	artist := client.Create(factories.Artist, func(a *models.Artist) { a.Name = "夜明けバンド" })
	client.Create(factories.Song.For("user", user).For("artist", artist), func(s *models.Song) { s.Title = "星の歌" })
	client.Create(factories.Song.For("user", user).For("artist", artist), func(s *models.Song) { s.Title = "月の歌" })
	client.Create(factories.Song.For("user", user).For("artist", artist).State(factories.Draft), func(s *models.Song) { s.Title = "星の下書き" })

	check := func(q string, want int) {
		t.Helper()
		client.Get("/songs?q="+url.QueryEscape(q)).AssertOK().AssertInertia("songs/Index").AssertProp("songs.total", want)
	}
	check("", 2)
	check("星", 1)
	check("夜明け 星", 1)
	check("夜明け　月", 1) // 全角スペースも区切り
	check("夜明け 太陽", 0)

	client.Get("/songs?q="+url.QueryEscape("　 ")).AssertProp("searched", false)
	client.Get("/songs?q="+url.QueryEscape("太陽")).AssertProp("searched", true)
}

func TestRankingOrdersByViews(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Song.For("user", user), func(s *models.Song) { s.Title = "少ない"; s.Views = 3 })
	client.Create(factories.Song.For("user", user), func(s *models.Song) { s.Title = "多い"; s.Views = 300 })
	client.Create(factories.Song.For("user", user).State(factories.Draft), func(s *models.Song) { s.Title = "下書き"; s.Views = 9000 })

	client.Get("/ranking").AssertOK().AssertInertia("Ranking").
		AssertProp("songs.total", 2).
		AssertProp("songs.data.0.title", "多い").
		AssertProp("songs.data.1.title", "少ない")
}

func TestArtistsListOnlyThoseWithPublishedSongs(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	shown := client.Create(factories.Artist, func(a *models.Artist) { a.Name = "公開バンド" })
	hidden := client.Create(factories.Artist, func(a *models.Artist) { a.Name = "下書きだけ" })
	client.Create(factories.Song.For("user", user).For("artist", shown))
	client.Create(factories.Song.For("user", user).For("artist", shown).State(factories.Draft))
	client.Create(factories.Song.For("user", user).For("artist", hidden).State(factories.Draft))

	client.Get("/artists").AssertOK().AssertInertia("artists/Index").
		AssertProp("artists.total", 1).
		AssertProp("artists.data.0.name", "公開バンド").
		AssertProp("artists.data.0.songs_count", 1)

	client.Get("/artists?q="+url.QueryEscape("下書き")).AssertProp("artists.total", 0)

	client.Get(fmt.Sprintf("/artists/%d", shown.ID)).AssertOK().AssertInertia("artists/Show").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("songs", 1) })
	client.Get("/artists/999999999").AssertNotFound()
}

func TestHomeShowsPublishedSongs(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Song.For("user", user))
	client.Create(factories.Song.For("user", user).State(factories.Draft))

	client.Get("/").AssertOK().AssertInertia("Home").AssertProp("songCount", 1).AssertProp("artistCount", 1)
}

func TestDraftsAreVisibleOnlyToTheirOwner(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	draft := createSong(t, client, &owner, factories.DraftOverride)

	client.Get(songPath(draft)).AssertNotFound()
	client.ActingAs(&other).Get(songPath(draft)).AssertNotFound()
	client.ActingAs(&other).Get(songPath(draft, "/history")).AssertNotFound()
	client.ActingAs(&other).Get(songPath(draft, "/revisions/1")).AssertNotFound()
	client.ActingAs(&owner).Get(songPath(draft)).AssertOK().AssertProp("song.is_published", false)

	// 下書きは閲覧数を数えない...
	if got := reload[models.Song](t, client, draft.ID); got.Views != 0 {
		t.Errorf("draft views = %d, want 0", got.Views)
	}
}

func TestSongPageCountsAViewOncePerSession(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	song := createSong(t, client, &owner)

	client.Get(songPath(song)).AssertOK().AssertInertia("songs/Show").
		AssertProp("song.title", song.Title).
		AssertProp("canUpdate", false).
		AssertProp("latestRevision.number", 1)
	client.Get(songPath(song)).AssertOK()
	client.NewBrowser().Get(songPath(song)).AssertOK()

	if got := reload[models.Song](t, client, song.ID); got.Views != 2 {
		t.Errorf("views = %d, want 2 (one per session)", got.Views)
	}
}

func TestSongPageNeverShowsOtherPeoplesEmail(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	song := createSong(t, client, &owner)

	res := client.Get(songPath(song)).AssertOK().
		AssertProp("song.user.name", owner.Name).
		AssertPropMissing("song.user.email").
		AssertPropMissing("latestRevision.user.email")
	res.AssertDontSee(owner.Email)

	viewer := client.Create(factories.User)
	client.ActingAs(&viewer).Get(songPath(song)).AssertDontSee(owner.Email)
	client.ActingAs(&viewer).Get(songPath(song, "/history")).AssertDontSee(owner.Email)
	client.ActingAs(&viewer).Get(songPath(song, "/revisions/1")).AssertDontSee(owner.Email)
	client.Get("/songs").AssertDontSee(owner.Email)
}

func TestSongPageShowsTheSetlistNavigationOnlyForOwnSetlists(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	stranger := client.Create(factories.User)
	first := createSong(t, client, &user)
	second := createSong(t, client, &user)
	third := createSong(t, client, &user)
	setlist := client.Create(factories.Setlist, func(s *models.Setlist) { s.UserID = user.ID })
	for i, song := range []models.Song{first, second, third} {
		addToSetlist(t, client, setlist, song, i+1)
	}

	client.ActingAs(&user).Get(fmt.Sprintf("%s?setlist=%d", songPath(second), setlist.ID)).AssertOK().
		AssertProp("setlistNav.number", 2).
		AssertProp("setlistNav.total", 3).
		AssertProp("setlistNav.prev.id", first.ID).
		AssertProp("setlistNav.next.id", third.ID)

	client.ActingAs(&stranger).Get(fmt.Sprintf("%s?setlist=%d", songPath(second), setlist.ID)).AssertOK().
		AssertProp("setlistNav", nil)
	client.Get(fmt.Sprintf("%s?setlist=%d", songPath(second), setlist.ID)).AssertOK().AssertProp("setlistNav", nil)
}

func TestPostingASongCreatesTheFirstRevision(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/songs/create").AssertOK().AssertInertia("songs/Form")

	client.ActingAs(&user).WithoutRedirects().Post("/songs", songForm("  新しい曲 ", "新しいバンド", "[C]歌[G]詞")).AssertFound()

	song, err := model.Query[models.Song]().With("artist").WhereEq("title", "新しい曲").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if song.UserID != user.ID || song.Artist.Name != "新しいバンド" || song.Capo != 2 || *song.BPM != 120 || !song.Published() {
		t.Errorf("song = %+v", song)
	}
	client.AssertDatabaseHas("song_revisions", db.Values{"song_id": song.ID, "number": 1, "user_id": user.ID, "title": "新しい曲"})

	// 同じアーティスト名なら同じアーティストに入る...
	client.ActingAs(&user).Post("/songs", songForm("二曲目", "新しいバンド", "[Am]歌"))
	client.AssertDatabaseCount("artists", 1)
}

func TestPostingASongRedirectsToIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	res := client.ActingAs(&user).WithoutRedirects().Post("/songs", songForm("行き先", "バンド", "[C]歌"))
	song, err := model.Query[models.Song]().WhereEq("title", "行き先").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertRedirect(songPath(song))
}

func TestSongValidationMessagesAreJapanese(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	form := songForm("", "", "コードの無い本文")
	form.Set("original_key", "H")
	form.Set("capo", "12")
	form.Set("bpm", "10")

	client.ActingAs(&user).From("/songs/create").Post("/songs", form).
		AssertInvalidMessage("title", "曲名を入力してください。").
		AssertInvalidMessage("artist_name", "アーティスト名を入力してください。").
		AssertInvalidMessage("original_key", "原曲キーの値が正しくありません。").
		AssertInvalidMessage("capo", "カポは0から11の間で指定してください。").
		AssertInvalidMessage("bpm", "BPMは20から300の間で指定してください。").
		AssertInvalidMessage("body", "本文にコードがありません。")
	client.AssertDatabaseEmpty("songs")
}

func TestAnyoneLoggedInCanEditAPublishedSong(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	editor := client.Create(factories.User)
	song := createSong(t, client, &owner)

	client.ActingAs(&editor).Get(songPath(song, "/edit")).AssertOK().AssertInertia("songs/Form").
		AssertProp("baseRevision", 1).
		AssertProp("canPublish", false).
		AssertProp("canDelete", false)

	form := songForm("直した曲", "直したバンド", "[F]直した")
	form.Set("base_revision", "1")
	form.Set("summary", "サビを修正")
	form.Set("is_published", "0") // 投稿者以外は公開状態を変えられない
	client.ActingAs(&editor).WithoutRedirects().Put(songPath(song), form).AssertRedirect(songPath(song))

	updated := reload[models.Song](t, client, song.ID)
	if updated.Title != "直した曲" || !updated.Published() {
		t.Errorf("song = %+v, want the new title and still published", updated)
	}
	client.AssertDatabaseHas("song_revisions", db.Values{"song_id": song.ID, "number": 2, "user_id": editor.ID, "summary": "サビを修正"})
}

func TestOwnersCanUnpublishTheirSong(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	song := createSong(t, client, &owner)

	form := songForm(song.Title, "バンド", song.Body)
	form.Set("base_revision", "1")
	form.Set("is_published", "0")
	client.ActingAs(&owner).Put(songPath(song), form)

	if updated := reload[models.Song](t, client, song.ID); updated.Published() {
		t.Error("the owner could not unpublish the song")
	}
}

func TestEditingKeepsTheViewCount(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	song := createSong(t, client, &owner, func(s *models.Song) { s.Views = 42 })

	form := songForm("題名", "バンド", "[C]本文")
	form.Set("base_revision", "1")
	client.ActingAs(&owner).WithoutRedirects().Put(songPath(song), form).AssertFound()

	if updated := reload[models.Song](t, client, song.ID); updated.Views != 42 {
		t.Errorf("views = %d, want 42", updated.Views)
	}
}

func TestSavingOverSomeoneElsesEditIsAConflict(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	song := createSong(t, client, &owner)

	// 編集を始めた後に、他の人が第 2 版を保存した...
	first := songForm("先に保存", "バンド", "[C]先")
	first.Set("base_revision", "1")
	client.ActingAs(&owner).Put(songPath(song), first)

	late := songForm("後から保存", "バンド", "[G]後")
	late.Set("base_revision", "1")
	client.ActingAs(&owner).From(songPath(song, "/edit")).Put(songPath(song), late).
		AssertInvalidMessage("conflict", "他の人がこの曲を更新しました")

	if updated := reload[models.Song](t, client, song.ID); updated.Title != "先に保存" {
		t.Errorf("title = %q, the late save overwrote the first", updated.Title)
	}
	client.AssertDatabaseCount("song_revisions", 2)
}

func TestSavingWithoutChangesAddsNoRevision(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	song := createSong(t, client, &owner)
	artist := reload[models.Artist](t, client, song.ArtistID)

	form := url.Values{
		"title": {song.Title}, "artist_name": {artist.Name}, "capo": {strconv.Itoa(song.Capo)},
		"body": {song.Body}, "is_published": {"1"}, "base_revision": {"1"},
	}
	client.ActingAs(&owner).Put(songPath(song), form).AssertOK()
	client.AssertDatabaseCount("song_revisions", 1)
}

func TestDraftsCanOnlyBeEditedByTheirOwner(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	draft := createSong(t, client, &owner, factories.DraftOverride)

	client.ActingAs(&other).Get(songPath(draft, "/edit")).AssertForbidden()
	client.ActingAs(&other).Put(songPath(draft), songForm("x", "y", "[C]z")).AssertForbidden()
	client.ActingAs(&owner).Get(songPath(draft, "/edit")).AssertOK().AssertProp("canPublish", true)
}

func TestOnlyTheOwnerCanDeleteASong(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	other := client.Create(factories.User)
	song := createSong(t, client, &owner)

	client.Delete(songPath(song)).AssertRedirect("/login")
	client.ActingAs(&other).Delete(songPath(song)).AssertForbidden()
	client.AssertModelExists(&song)

	client.ActingAs(&owner).WithoutRedirects().Delete(songPath(song)).AssertRedirect("/dashboard")
	client.AssertModelMissing(&song)
}

func TestHistoryAndRevisionDiff(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	song := createSong(t, client, &owner, func(s *models.Song) { s.Body = "[C]一行目\n[G]二行目" })
	artist := reload[models.Artist](t, client, song.ArtistID)

	form := songForm(song.Title, artist.Name, "[C]一行目\n[Am]二行目")
	form.Set("base_revision", "1")
	form.Set("bpm", "")
	form.Set("summary", "二行目を直す")
	client.ActingAs(&owner).Put(songPath(song), form)

	client.Get(songPath(song, "/history")).AssertOK().AssertInertia("songs/History").
		AssertProp("revisions.total", 2).
		AssertProp("revisions.data.0.number", 2).
		AssertProp("revisions.data.0.summary", "二行目を直す")

	client.ActingAs(&owner).Get(songPath(song, "/revisions/2")).AssertOK().AssertInertia("songs/Revision").
		AssertProp("isLatest", true).
		AssertProp("canUpdate", true).
		AssertProp("previous.number", 1).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Where("diff", func(rows []map[string]any) bool {
				var removed, added bool
				for _, row := range rows {
					removed = removed || (row["type"] == "removed" && row["line"] == "[G]二行目")
					added = added || (row["type"] == "added" && row["line"] == "[Am]二行目")
				}
				return removed && added
			}).Where("changes", func(changes []map[string]any) bool {
				// 本文以外で変わった項目（原曲キー）も並ぶ...
				for _, c := range changes {
					if c["label"] == "原曲キー" && c["old"] == "不明" && c["new"] == "G" {
						return true
					}
				}
				return false
			})
		})

	client.Get(songPath(song, "/revisions/1")).AssertOK().AssertProp("isLatest", false).AssertProp("previous", nil)
	client.Get(songPath(song, "/revisions/3")).AssertNotFound()
}

func TestRestoringARevisionRecordsANewOne(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	editor := client.Create(factories.User)
	song := createSong(t, client, &owner, func(s *models.Song) { s.Title = "元の題名" })
	artist := reload[models.Artist](t, client, song.ArtistID)

	form := songForm("壊れた題名", artist.Name, "[C]壊れた")
	form.Set("base_revision", "1")
	client.ActingAs(&owner).Put(songPath(song), form)

	client.Post(songPath(song, "/revisions/1/restore"), nil).AssertRedirect("/login")

	client.ActingAs(&editor).WithoutRedirects().Post(songPath(song, "/revisions/1/restore"), nil).AssertRedirect(songPath(song))

	if restored := reload[models.Song](t, client, song.ID); restored.Title != "元の題名" {
		t.Errorf("title = %q, want 元の題名", restored.Title)
	}
	client.AssertDatabaseHas("song_revisions", db.Values{"song_id": song.ID, "number": 3, "user_id": editor.ID, "summary": "第 1 版に戻す"})
}

func TestChordPreviewParsesAndConverts(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.PostJSON("/chord-previews", map[string]any{"body": "[C]歌"}).AssertUnauthorized()

	client.ActingAs(&user).PostJSON("/chord-previews", map[string]any{"body": "C     G\n歌詞の途中", "convert": true}).
		AssertOK().
		AssertJSONPath("body", "[C]歌詞の[G]途中") // 全角は 2 桁として位置を合わせる
}

func TestArtistSuggestionsMatchThePrefix(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Artist, func(a *models.Artist) { a.Name = "スピッツ" })
	client.Create(factories.Artist, func(a *models.Artist) { a.Name = "スーパーカー" })
	client.Create(factories.Artist, func(a *models.Artist) { a.Name = "ザ・スピッツ" })

	client.ActingAs(&user).GetJSON("/artist-suggestions?q=" + url.QueryEscape("スピ")).AssertOK().AssertJSON([]string{"スピッツ"})
}
