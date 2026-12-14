// Package setlists は自分のセットリスト（演奏順の曲リスト）...
package setlists

import (
	"context"
	"regexp"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/rules"
)

type SetlistForm struct {
	Name        string     `json:"name"`
	PerformedOn *date.Date `json:"performed_on"`
	// SongID は曲ページから作ったとき、その曲を最初の 1 曲として入れる...
	SongID *int64 `json:"song_id"`
}

func (f *SetlistForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rules.Required("セットリスト名"), rules.Max(100, "セットリスト名")),
		rule.Field(&f.PerformedOn),
		rule.Field(&f.SongID),
	)
}

type ShowQuery struct {
	Q string `json:"q"`
}

type Entry struct {
	models.Song
	Viewable bool `json:"viewable"`
}

var blank = regexp.MustCompile(`[\s　]+`)

func Index(r *web.Request) *web.Response {
	setlists, err := model.Query[models.Setlist]().
		WhereEq("user_id", models.CurrentUser(r).ID).
		WithCount("songs").
		Latest("updated_at").
		OrderByDesc("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("setlists/Index", inertia.Props{"setlists": setlists})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[SetlistForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	setlist := models.Setlist{UserID: user.ID, Name: form.Name, PerformedOn: form.PerformedOn}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &setlist); err != nil {
			return err
		}
		if form.SongID == nil {
			return nil
		}

		song, err := model.Find[models.Song](ctx, *form.SongID)
		if err != nil || !models.CanViewSong(user, &song) {
			return nil
		}

		_, err = actions.AddSongToSetlist(ctx, &setlist, song.ID)

		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	// 曲ページから作ったときはその場に残る...
	if form.SongID != nil {
		inertia.Flash(r, "setlistNotice", "「"+setlist.Name+"」を作って追加しました")

		return web.Back()
	}

	return web.RedirectRoute("setlists.show", "setlist", setlist.ID)
}

func Show(r *web.Request) *web.Response {
	setlist, res := find(r)
	if res != nil {
		return res
	}

	user := models.CurrentUser(r)
	entries, err := model.Related[models.SetlistEntry](setlist, "songs").With("artist").OrderBy("setlist_song.position").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	songs := make([]Entry, 0, len(entries))
	ids := make([]int64, 0, len(entries))
	for _, e := range entries {
		songs = append(songs, Entry{Song: e.Song, Viewable: models.CanViewSong(user, &e.Song)})
		ids = append(ids, e.ID)
	}

	query, err := r.Query[ShowQuery]()
	if err != nil {
		return web.Fail(err)
	}

	searched := blank.ReplaceAllString(query.Q, "") != ""
	results := []models.Song{}
	if searched {
		results, err = model.Query[models.Song]().
			Scope(models.VisibleTo(user)).
			Scope(models.Search(query.Q)).
			When(len(ids) > 0, func(q *model.Builder[models.Song]) *model.Builder[models.Song] { return q.WhereNotIn("id", ids) }).
			With("artist").
			OrderByDesc("views").
			Limit(10).
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("setlists/Show", inertia.Props{
		"setlist":  setlist,
		"songs":    songs,
		"q":        query.Q,
		"searched": searched,
		"results":  results,
		"first":    firstViewable(songs),
	})
}

func Update(r *web.Request) *web.Response {
	setlist, res := find(r)
	if res != nil {
		return res
	}

	form, err := r.Validate[SetlistForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, setlist, db.Values{"name": form.Name, "performed_on": form.PerformedOn}); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	setlist, res := find(r)
	if res != nil {
		return res
	}

	if err := model.Delete(r, setlist); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("setlists.index")
}

// 他の人の下書きに戻された曲は開けないので、演奏の順番からも外す...
func firstViewable(songs []Entry) *int64 {
	i := slices.IndexFunc(songs, func(e Entry) bool { return e.Viewable })
	if i < 0 {
		return nil
	}

	return &songs[i].ID
}

// find は自分のセットリストだけ。他人のものは有無も伏せて 404...
func find(r *web.Request) (*models.Setlist, *web.Response) {
	setlist, err := model.Query[models.Setlist]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "setlist")
	if err != nil {
		return nil, web.Fail(err)
	}

	return &setlist, nil
}
