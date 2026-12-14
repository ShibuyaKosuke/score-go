package songs

import (
	"database/sql"
	"errors"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/chordpro"
)

type ShowQuery struct {
	Setlist int64 `json:"setlist"`
}

type SetlistNav struct {
	Setlist models.Setlist `json:"setlist"`
	Number  int            `json:"number"`
	Total   int            `json:"total"`
	Prev    *models.Song   `json:"prev"`
	Next    *models.Song   `json:"next"`
}

type SetlistChoice struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	SongsCount int    `json:"songs_count"`
	Selected   bool   `json:"selected"`
}

func Show(r *web.Request) *web.Response {
	song, err := model.Query[models.Song]().With("artist", "user").FromRoute(r, "song")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if !models.CanViewSong(user, &song) {
		return web.Abort(404)
	}

	if err := countView(r, &song); err != nil {
		return web.Fail(err)
	}

	latest, err := model.Query[models.SongRevision]().With("user").WhereEq("song_id", song.ID).OrderByDesc("number").First(r)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return web.Fail(err)
	}

	related, err := model.Query[models.Song]().
		Scope(models.PublishedSongs).
		WhereEq("artist_id", song.ArtistID).
		WhereNotIn("id", []int64{song.ID}).
		OrderByDesc("views").
		Limit(10).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	favoriteCount, err := db.Table("favorites").WhereEq("song_id", song.ID).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{
		"song":           song,
		"blocks":         chordpro.Parse(song.Body),
		"chords":         chordpro.Chords(song.Body),
		"latestRevision": nil,
		"related":        related,
		"favoriteCount":  favoriteCount,
		"favorited":      false,
		"canUpdate":      false,
		"viewerSettings": nil,
		"songSettings":   nil,
		"setlistNav":     nil,
		"setlists":       []SetlistChoice{},
	}
	if latest.ID != 0 {
		props["latestRevision"] = latest
	}

	if user != nil {
		if err := addUserProps(r, user, &song, props); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("songs/Show", props)
}

// countView は同じセッションからの再読込を数えない...
func countView(r *web.Request, song *models.Song) error {
	if !song.Published() {
		return nil
	}

	viewed, _ := r.Session().Value[[]int64]("viewed_songs")
	if slices.Contains(viewed, song.ID) {
		return nil
	}

	r.Session().Put("viewed_songs", append(viewed, song.ID))

	return model.Increment(r, song, "views", 1)
}

func addUserProps(r *web.Request, user *models.User, song *models.Song, props inertia.Props) error {
	canUpdate, err := auth.Allows(r, user, models.UpdateSong(song))
	if err != nil {
		return err
	}
	props["canUpdate"] = canUpdate
	if user.ViewerSettings != nil {
		props["viewerSettings"] = user.ViewerSettings.V
	}

	setting, err := model.Query[models.SongViewSetting]().WhereEq("user_id", user.ID).WhereEq("song_id", song.ID).First(r)
	if err == nil {
		props["songSettings"] = map[string]int{"transpose": setting.Transpose, "capo": setting.Capo}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	favorited, err := db.Table("favorites").WhereEq("user_id", user.ID).WhereEq("song_id", song.ID).Exists(r)
	if err != nil {
		return err
	}
	props["favorited"] = favorited

	choices, err := setlistChoices(r, user, song)
	if err != nil {
		return err
	}
	props["setlists"] = choices

	var query ShowQuery
	if err := r.QueryInto(&query); err != nil {
		return err
	}
	if query.Setlist != 0 {
		nav, err := setlistNav(r, user, song, query.Setlist)
		if err != nil {
			return err
		}
		props["setlistNav"] = nav
	}

	return nil
}

func setlistChoices(r *web.Request, user *models.User, song *models.Song) ([]SetlistChoice, error) {
	setlists, err := model.Query[models.Setlist]().
		WhereEq("user_id", user.ID).
		WithCount("songs").
		Latest("updated_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return nil, err
	}

	selected, err := db.Table("setlist_song").
		Join("setlists", "setlists.id", "=", "setlist_song.setlist_id").
		WhereEq("setlists.user_id", user.ID).
		WhereEq("setlist_song.song_id", song.ID).
		Pluck[int64](r, "setlist_song.setlist_id")
	if err != nil {
		return nil, err
	}

	choices := make([]SetlistChoice, 0, len(setlists))
	for _, s := range setlists {
		choices = append(choices, SetlistChoice{
			ID:         s.ID,
			Name:       s.Name,
			SongsCount: *s.SongsCount,
			Selected:   slices.Contains(selected, s.ID),
		})
	}

	return choices, nil
}

// setlistNav はセットリストから開いたときの前後の曲。自分のセットリストに入っている曲でなければ出さない...
func setlistNav(r *web.Request, user *models.User, song *models.Song, setlistID int64) (*SetlistNav, error) {
	setlist, err := model.Query[models.Setlist]().WhereEq("user_id", user.ID).WhereEq("id", setlistID).First(r)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	entries, err := model.Related[models.SetlistEntry](&setlist, "songs").OrderBy("setlist_song.position").Get(r)
	if err != nil {
		return nil, err
	}

	// 他の人の下書きに戻された曲は開けないので飛ばす...
	var songs []models.Song
	for _, e := range entries {
		if models.CanViewSong(user, &e.Song) {
			songs = append(songs, e.Song)
		}
	}

	index := slices.IndexFunc(songs, func(s models.Song) bool { return s.ID == song.ID })
	if index < 0 {
		return nil, nil
	}

	nav := &SetlistNav{Setlist: setlist, Number: index + 1, Total: len(songs)}
	if index > 0 {
		nav.Prev = &songs[index-1]
	}
	if index+1 < len(songs) {
		nav.Next = &songs[index+1]
	}

	return nav, nil
}
