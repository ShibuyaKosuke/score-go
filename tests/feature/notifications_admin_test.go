package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestNotificationsAreSharedAndCanBeOpened(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)
	song := createSong(t, client, &user)
	mine := createNotification(t, client, user.ID, "「歌」の下書きができました", songPath(song))
	createNotification(t, client, user.ID, "二件目", "/songs/from-audio")
	theirs := createNotification(t, client, other.ID, "他人の通知", "/")

	client.ActingAs(&user).Get("/dashboard").AssertOK().
		AssertProp("notifications.0.read", false).
		AssertPropMissing("notifications.2")

	client.ActingAs(&user).WithoutRedirects().Post("/notifications/"+mine.ID+"/read", nil).AssertRedirect(songPath(song))
	client.AssertDatabaseMissing("notifications", db.Values{"id": mine.ID, "read_at": nil})

	client.ActingAs(&user).Post("/notifications/"+theirs.ID+"/read", nil).AssertNotFound()
	client.AssertDatabaseHas("notifications", db.Values{"id": theirs.ID, "read_at": nil})

	client.ActingAs(&user).From("/dashboard").Delete("/notifications").AssertRedirectBack()
	client.AssertDatabaseMissing("notifications", db.Values{"notifiable_id": user.ID, "read_at": nil})
	client.AssertDatabaseHas("notifications", db.Values{"id": theirs.ID, "read_at": nil})
}

func TestGuestsHaveNoNotifications(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertProp("notifications", []any{})
	client.WithoutRedirects().Delete("/notifications").AssertRedirect("/login")
}

func TestOnlyAdminsSeeTheAdminPages(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	admin := client.Create(factories.User.State(factories.Admin))
	createSong(t, client, &user)

	client.ActingAs(&user).Get("/admin").AssertForbidden()

	client.ActingAs(&admin).Get("/admin").AssertOK().AssertInertia("admin/Index").
		AssertProp("tab", "overview").
		AssertProp("stats.0.value", "2 人").
		AssertProp("stats.2.value", "1 曲")
	client.ActingAs(&admin).Get("/admin?tab=analyses").AssertOK().AssertProp("analyses", []any{})
	client.ActingAs(&admin).Get("/admin?tab=users&q="+user.Email).AssertOK().
		AssertProp("users.total", 1).
		AssertProp("users.data.0.email", user.Email).
		AssertProp("users.data.0.songs_count", 1)
	client.ActingAs(&admin).Get("/admin?tab=songs").AssertOK().AssertProp("songs.total", 1)
	client.ActingAs(&admin).Get("/admin?tab=bogus").AssertOK().AssertProp("tab", "overview")
}

func TestPagesAskSearchEnginesNotToIndex(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertHeader("X-Robots-Tag", "noindex, nofollow")
	client.Get("/no-such-page").AssertNotFound().AssertHeader("X-Robots-Tag", "noindex, nofollow")
}

func createNotification(t *testing.T, client *laraveltest.Client, userID int64, message, url string) models.Notification {
	t.Helper()

	data, _ := json.Marshal(models.NotificationData{Message: message, URL: url, Status: "done"})
	n := models.Notification{
		Type:           models.AudioAnalysisFinishedType,
		NotifiableType: models.UserMorphType,
		NotifiableID:   userID,
		Data:           string(data),
	}
	if err := model.Create(client.Context(), &n); err != nil {
		t.Fatal(err)
	}

	return n
}
