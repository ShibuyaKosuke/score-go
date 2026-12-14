package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestFavorites(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	user := client.Create(factories.User)
	song := createSong(t, client, &owner)
	draft := createSong(t, client, &owner, factories.DraftOverride)

	client.WithoutRedirects().Post(songPath(song, "/favorite"), nil).AssertRedirect("/login")

	client.ActingAs(&user).From(songPath(song)).Post(songPath(song, "/favorite"), nil).AssertRedirectBack()
	client.ActingAs(&user).From(songPath(song)).Post(songPath(song, "/favorite"), nil).AssertRedirectBack() // 2 回押しても 1 件
	client.AssertDatabaseCount("favorites", 1)
	client.ActingAs(&user).Get(songPath(song)).AssertProp("favorited", true).AssertProp("favoriteCount", 1)

	// 他人の下書きはお気に入りにできない...
	client.ActingAs(&user).Post(songPath(draft, "/favorite"), nil).AssertNotFound()

	client.ActingAs(&user).From(songPath(song)).Delete(songPath(song, "/favorite")).AssertRedirectBack()
	client.AssertDatabaseEmpty("favorites")
}

func TestViewerSettingsAreSavedPartially(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := createSong(t, client, &user)

	client.PutJSON("/viewer-settings", map[string]any{"fontSize": 20}).AssertUnauthorized()

	// ActingAs は渡した時点のユーザーを使い回すので、保存を重ねる確認は実際にログインして行う...
	browser := client.NewBrowser()
	browser.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertOK()
	browser.PutJSON("/viewer-settings", map[string]any{"fontSize": 20, "showDiagrams": false}).AssertNoContent()
	browser.PutJSON("/viewer-settings", map[string]any{"speed": 7}).AssertNoContent()
	browser.PutJSON("/viewer-settings", map[string]any{"fontSize": 99}).AssertUnprocessable().AssertInvalid("fontSize")

	browser.Get(songPath(song)).
		AssertProp("viewerSettings.fontSize", 20).
		AssertProp("viewerSettings.speed", 7).
		AssertProp("viewerSettings.showDiagrams", false)
}

func TestSongViewSettingsAreRememberedPerSong(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := createSong(t, client, &user, func(s *models.Song) { s.Capo = 2 })

	client.ActingAs(&user).PutJSON(songPath(song, "/viewer-settings"), map[string]any{"transpose": 3, "capo": 0}).AssertNoContent()
	client.AssertDatabaseHas("song_view_settings", db.Values{"user_id": user.ID, "song_id": song.ID, "transpose": 3, "capo": 0})
	client.ActingAs(&user).Get(songPath(song)).AssertProp("songSettings.transpose", 3).AssertProp("songSettings.capo", 0)

	client.ActingAs(&user).PutJSON(songPath(song, "/viewer-settings"), map[string]any{"transpose": 9, "capo": 0}).AssertInvalid("transpose")

	// 登録時の状態（移調なし・登録時のカポ）に戻したら消す...
	client.ActingAs(&user).PutJSON(songPath(song, "/viewer-settings"), map[string]any{"transpose": 0, "capo": 2}).AssertNoContent()
	client.AssertDatabaseEmpty("song_view_settings")
	client.ActingAs(&user).Get(songPath(song)).AssertProp("songSettings", nil)
}

func TestSetlistsAreCreatedListedAndRenamed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/setlists").Post("/setlists", url.Values{"name": {""}}).
		AssertInvalidMessage("name", "セットリスト名を入力してください。")

	client.ActingAs(&user).WithoutRedirects().Post("/setlists", url.Values{"name": {"秋ライブ"}, "performed_on": {"2026-10-20"}}).AssertFound()
	setlist, err := model.Query[models.Setlist]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if setlist.Name != "秋ライブ" || setlist.PerformedOn == nil || setlist.PerformedOn.String() != "2026-10-20" {
		t.Errorf("setlist = %+v", setlist)
	}

	client.ActingAs(&user).Get("/setlists").AssertOK().AssertInertia("setlists/Index").AssertProp("setlists.0.name", "秋ライブ")

	path := fmt.Sprintf("/setlists/%d", setlist.ID)
	client.ActingAs(&user).From(path).Put(path, url.Values{"name": {"冬ライブ"}, "performed_on": {""}}).AssertRedirectBackWithoutErrors()
	renamed := reload[models.Setlist](t, client, setlist.ID)
	if renamed.Name != "冬ライブ" || renamed.PerformedOn != nil {
		t.Errorf("renamed = %+v", renamed)
	}

	client.ActingAs(&user).WithoutRedirects().Delete(path).AssertRedirect("/setlists")
	client.AssertModelMissing(&setlist)
}

func TestOtherPeoplesSetlistsAreHidden(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	stranger := client.Create(factories.User)
	song := createSong(t, client, &owner)
	setlist := client.Create(factories.Setlist, func(s *models.Setlist) { s.UserID = owner.ID })
	path := fmt.Sprintf("/setlists/%d", setlist.ID)

	client.ActingAs(&stranger).Get(path).AssertNotFound()
	client.ActingAs(&stranger).Put(path, url.Values{"name": {"乗っ取り"}}).AssertNotFound()
	client.ActingAs(&stranger).Delete(path).AssertNotFound()
	client.ActingAs(&stranger).Post(path+"/songs", url.Values{"song_id": {fmt.Sprint(song.ID)}}).AssertNotFound()
	client.ActingAs(&stranger).Get("/setlists").AssertOK().AssertProp("setlists", []any{})
	client.AssertModelExists(&setlist)
	client.AssertDatabaseEmpty("setlist_song")
}

func TestSongsCanBeAddedMovedAndRemoved(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	a := createSong(t, client, &user)
	b := createSong(t, client, &user)
	c := createSong(t, client, &user)
	setlist := client.Create(factories.Setlist, func(s *models.Setlist) { s.UserID = user.ID })
	base := fmt.Sprintf("/setlists/%d/songs", setlist.ID)

	for _, song := range []models.Song{a, b, c, a} { // 同じ曲は 2 回入らない
		client.ActingAs(&user).From(songPath(song)).Post(base, url.Values{"song_id": {fmt.Sprint(song.ID)}}).AssertRedirectBack()
	}
	assertOrder(t, client, setlist, a, b, c)

	client.ActingAs(&user).From("/x").Put(fmt.Sprintf("%s/%d", base, c.ID), url.Values{"position": {"0"}}).AssertRedirectBack()
	assertOrder(t, client, setlist, c, a, b)

	client.ActingAs(&user).From("/x").Delete(fmt.Sprintf("%s/%d", base, c.ID)).AssertRedirectBack()
	assertOrder(t, client, setlist, a, b)

	client.ActingAs(&user).Get(fmt.Sprintf("/setlists/%d", setlist.ID)).AssertOK().AssertInertia("setlists/Show").
		AssertProp("songs.0.id", a.ID).
		AssertProp("first", a.ID)
}

func TestSetlistSearchFindsSongsNotYetAdded(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	in := createSong(t, client, &user, func(s *models.Song) { s.Title = "入っている歌" })
	createSong(t, client, &user, func(s *models.Song) { s.Title = "入っていない歌" })
	setlist := client.Create(factories.Setlist, func(s *models.Setlist) { s.UserID = user.ID })
	addToSetlist(t, client, setlist, in, 1)

	client.ActingAs(&user).Get(fmt.Sprintf("/setlists/%d?q=%s", setlist.ID, url.QueryEscape("歌"))).AssertOK().
		AssertProp("searched", true).
		AssertProp("results.0.title", "入っていない歌").
		AssertPropMissing("results.1")
}

func TestOtherPeoplesDraftsCannotBeAddedToASetlist(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	draft := createSong(t, client, &other, factories.DraftOverride)
	setlist := client.Create(factories.Setlist, func(s *models.Setlist) { s.UserID = user.ID })

	client.ActingAs(&user).From("/x").Post(fmt.Sprintf("/setlists/%d/songs", setlist.ID), url.Values{"song_id": {fmt.Sprint(draft.ID)}}).
		AssertInvalidMessage("song_id", "曲が見つかりません。")
	client.AssertDatabaseEmpty("setlist_song")
}

func TestASetlistHoldsAtMostAHundredSongs(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	setlist := client.Create(factories.Setlist, func(s *models.Setlist) { s.UserID = user.ID })
	songs := client.CreateMany(models.MaxSetlistSongs+1, factories.Song.For("user", user))
	for i, song := range songs[:models.MaxSetlistSongs] {
		addToSetlist(t, client, setlist, song, i+1)
	}

	client.ActingAs(&user).From("/x").Post(fmt.Sprintf("/setlists/%d/songs", setlist.ID), url.Values{"song_id": {fmt.Sprint(songs[100].ID)}}).
		AssertRedirectBack().
		AssertSessionWhere("inertia.flash_data.setlistNotice", func(notice string) bool { return strings.Contains(notice, "100 曲まで") })
	client.AssertDatabaseCount("setlist_song", models.MaxSetlistSongs)
	client.AssertDatabaseMissing("setlist_song", db.Values{"song_id": songs[100].ID})
}

func TestASetlistCanBeCreatedFromASongPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	song := createSong(t, client, &user)

	client.ActingAs(&user).From(songPath(song)).Post("/setlists", url.Values{"name": {"その場で作る"}, "song_id": {fmt.Sprint(song.ID)}}).
		AssertRedirectBack()

	setlist, err := model.Query[models.Setlist]().WhereEq("name", "その場で作る").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("setlist_song", db.Values{"setlist_id": setlist.ID, "song_id": song.ID, "position": 1})
	client.ActingAs(&user).Get(songPath(song)).AssertProp("setlists.0.selected", true)
}

func TestDashboardListsOwnSongsAndPublishedFavorites(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	mine := createSong(t, client, &user, factories.DraftOverride)
	liked := createSong(t, client, &other)
	hidden := createSong(t, client, &other)
	for _, song := range []models.Song{liked, hidden} {
		if err := db.Table("favorites").Insert(client.Context(), db.Values{"user_id": user.ID, "song_id": song.ID, "created_at": client.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	// お気に入りの後で下書きに戻された曲は並べない...
	if _, err := db.Table("songs").WhereEq("id", hidden.ID).Update(client.Context(), db.Values{"is_published": false}); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/dashboard").AssertOK().AssertInertia("Dashboard").
		AssertProp("mySongs.0.id", mine.ID).
		AssertPropMissing("mySongs.1").
		AssertProp("favorites.0.id", liked.ID).
		AssertPropMissing("favorites.1").
		AssertProp("analyses", []any{})
}

func assertOrder(t *testing.T, client *laraveltest.Client, setlist models.Setlist, songs ...models.Song) {
	t.Helper()

	got, err := db.Table("setlist_song").WhereEq("setlist_id", setlist.ID).OrderBy("position").Pluck[int64](client.Context(), "song_id")
	if err != nil {
		t.Fatal(err)
	}
	want := make([]int64, len(songs))
	for i, s := range songs {
		want[i] = s.ID
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Errorf("setlist order = %v, want %v", got, want)
	}
}
