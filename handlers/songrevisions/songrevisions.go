// Package songrevisions はコード譜の編集履歴。誰がいつ何を変えたかを見せる...
package songrevisions

import (
	"database/sql"
	"errors"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/support/chordpro"
	"app/support/linediff"
)

type Change struct {
	Label string `json:"label"`
	Old   string `json:"old"`
	New   string `json:"new"`
}

func Index(r *web.Request) *web.Response {
	song, res := visibleSong(r)
	if res != nil {
		return res
	}

	revisions, err := model.Query[models.SongRevision]().
		With("user").
		WhereEq("song_id", song.ID).
		OrderByDesc("number").
		Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("songs/History", inertia.Props{"song": song, "revisions": revisions})
}

func Show(r *web.Request) *web.Response {
	song, res := visibleSong(r)
	if res != nil {
		return res
	}

	revision, err := model.Query[models.SongRevision]().
		With("user", "artist").
		WhereEq("song_id", song.ID).
		FromRoute(r, "revision")
	if err != nil {
		return web.Fail(err)
	}

	previous, err := model.Query[models.SongRevision]().
		With("artist").
		WhereEq("song_id", song.ID).
		WhereEq("number", revision.Number-1).
		First(r)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return web.Fail(err)
	}
	hasPrevious := err == nil

	latest, err := model.Query[models.SongRevision]().WhereEq("song_id", song.ID).Max[int](r, "number")
	if err != nil {
		return web.Fail(err)
	}

	canUpdate := false
	if user := models.CurrentUser(r); user != nil {
		if canUpdate, err = auth.Allows(r, user, models.UpdateSong(song)); err != nil {
			return web.Fail(err)
		}
	}

	props := inertia.Props{
		"song":      song,
		"revision":  revision,
		"previous":  nil,
		"isLatest":  revision.Number == latest,
		"canUpdate": canUpdate,
		"changes":   []Change{},
		"diff":      linediff.Collapse(linediff.Compare("", revision.Body), 3),
		"blocks":    chordpro.Parse(revision.Body),
	}

	if hasPrevious {
		props["previous"] = previous
		props["changes"] = changes(&previous, &revision)
		props["diff"] = linediff.Collapse(linediff.Compare(previous.Body, revision.Body), 3)
	}

	return inertia.Render("songs/Revision", props)
}

func visibleSong(r *web.Request) (*models.Song, *web.Response) {
	song, err := model.Query[models.Song]().With("artist").FromRoute(r, "song")
	if err != nil {
		return nil, web.Fail(err)
	}

	if !models.CanViewSong(models.CurrentUser(r), &song) {
		return nil, web.Abort(404)
	}

	return &song, nil
}

// changes は本文以外で変わった項目（本文は行ごとの差分で別に出す）...
func changes(old, new *models.SongRevision) []Change {
	display := func(r *models.SongRevision) [6]string {
		key := "不明"
		if r.OriginalKey != nil {
			key = *r.OriginalKey
		}
		capo := "なし"
		if r.Capo != 0 {
			capo = strconv.Itoa(r.Capo)
		}
		bpm := ""
		if r.BPM != nil {
			bpm = strconv.Itoa(*r.BPM)
		}
		kana := ""
		if r.TitleKana != nil {
			kana = *r.TitleKana
		}
		artist := ""
		if r.Artist != nil {
			artist = r.Artist.Name
		}

		return [6]string{r.Title, kana, artist, key, capo, bpm}
	}

	labels := [6]string{"曲名", "曲名の読み", "アーティスト", "原曲キー", "カポ", "BPM"}
	before, after := display(old), display(new)

	result := []Change{}
	for i, label := range labels {
		if before[i] != after[i] {
			result = append(result, Change{Label: label, Old: before[i], New: after[i]})
		}
	}

	return result
}
