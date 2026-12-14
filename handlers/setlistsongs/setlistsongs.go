package setlistsongs

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type AddSong struct {
	SongID int64 `json:"song_id"`
}

func (f *AddSong) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.SongID, rule.Required))
}

type MoveSong struct {
	Position int `json:"position"`
}

func (f *MoveSong) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Position, rule.Present, rule.Min(0)))
}

// Store はセットリストに曲を足す（曲ページから）...
func Store(r *web.Request) *web.Response {
	setlist, res := findSetlist(r)
	if res != nil {
		return res
	}

	form, err := r.Validate[AddSong]()
	if err != nil {
		return web.Fail(err)
	}

	song, err := model.Find[models.Song](r, form.SongID)
	if err != nil || !models.CanViewSong(models.CurrentUser(r), &song) {
		return web.Invalid("song_id", "曲が見つかりません。")
	}

	added, err := actions.AddSongToSetlist(r, setlist, song.ID)
	if err != nil {
		return web.Fail(err)
	}

	if added {
		inertia.Flash(r, "setlistNotice", fmt.Sprintf("「%s」に追加しました", setlist.Name))
	} else {
		inertia.Flash(r, "setlistNotice", fmt.Sprintf("「%s」は %d 曲までです", setlist.Name, models.MaxSetlistSongs))
	}

	return web.Back()
}

// Update は曲の並び順を変える（0 始まりの位置）...
func Update(r *web.Request) *web.Response {
	setlist, res := findSetlist(r)
	if res != nil {
		return res
	}

	form, err := r.Validate[MoveSong]()
	if err != nil {
		return web.Fail(err)
	}

	songID, err := r.PathInt("song")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.MoveSongInSetlist(r, setlist, int64(songID), form.Position); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	setlist, res := findSetlist(r)
	if res != nil {
		return res
	}

	songID, err := r.PathInt("song")
	if err != nil {
		return web.Fail(err)
	}

	if err := actions.RemoveSongFromSetlist(r, setlist, int64(songID)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "setlistNotice", fmt.Sprintf("「%s」から外しました", setlist.Name))

	return web.Back()
}

// findSetlist は自分のセットリストだけ。他人のものは有無も伏せて 404...
func findSetlist(r *web.Request) (*models.Setlist, *web.Response) {
	setlist, err := model.Query[models.Setlist]().WhereEq("user_id", models.CurrentUser(r).ID).FromRoute(r, "setlist")
	if err != nil {
		return nil, web.Fail(err)
	}

	return &setlist, nil
}
