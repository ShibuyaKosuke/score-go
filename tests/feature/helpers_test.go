package feature_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

// createSong は投稿画面と同じく第 1 版も残す（ファクトリだけでは版ができない）...
func createSong(t *testing.T, client *laraveltest.Client, owner *models.User, overrides ...func(*models.Song)) models.Song {
	t.Helper()

	artist := client.Create(factories.Artist)
	song := client.Make(factories.Song.For("user", *owner).For("artist", artist), overrides...)
	if err := actions.CreateSong(client.Context(), &song); err != nil {
		t.Fatal(err)
	}

	return song
}

func songPath(song models.Song, suffix ...string) string {
	path := fmt.Sprintf("/songs/%d", song.ID)
	for _, s := range suffix {
		path += s
	}

	return path
}

func reload[T any](t *testing.T, client *laraveltest.Client, id int64) T {
	t.Helper()

	m, err := model.Find[T](client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}

	return m
}

func ptr[T any](v T) *T { return &v }

// deleteForm は本文付きの DELETE（Inertia の router.delete はフォームを送る）...
func deleteForm(path string, form url.Values) *http.Request {
	request := httptest.NewRequest(http.MethodDelete, path, strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	return request
}

func addToSetlist(t *testing.T, client *laraveltest.Client, setlist models.Setlist, song models.Song, position int) {
	t.Helper()

	err := db.Table("setlist_song").Insert(client.Context(), db.Values{
		"setlist_id": setlist.ID, "song_id": song.ID, "position": position, "created_at": client.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
}
