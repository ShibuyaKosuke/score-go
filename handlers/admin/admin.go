// Package admin は管理者だけが見る画面（閲覧のみ）...
package admin

import (
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

var tabs = []string{"overview", "analyses", "users", "songs"}

type Query struct {
	Tab string `json:"tab"`
	Q   string `json:"q"`
}

type Stat struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

func Show(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.Admin()); err != nil {
		return web.Fail(err)
	}

	query, err := r.Query[Query]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(tabs, query.Tab) {
		query.Tab = "overview"
	}

	props := inertia.Props{"tab": query.Tab, "q": query.Q}

	switch query.Tab {
	case "analyses":
		err = analyses(r, props)
	case "users":
		err = users(r, query.Q, props)
	case "songs":
		err = songs(r, query.Q, props)
	default:
		err = overview(r, props)
	}
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/Index", props)
}

func overview(r *web.Request, props inertia.Props) error {
	userCount, err := model.Query[models.User]().Count(r)
	if err != nil {
		return err
	}
	newUsers, err := model.Query[models.User]().WhereGe("created_at", date.Now(r).Add(-7*24*time.Hour)).Count(r)
	if err != nil {
		return err
	}
	published, err := model.Query[models.Song]().Scope(models.PublishedSongs).Count(r)
	if err != nil {
		return err
	}
	drafts, err := model.Query[models.Song]().WhereEq("is_published", false).Count(r)
	if err != nil {
		return err
	}

	all, err := model.Query[models.AudioAnalysis]().Get(r)
	if err != nil {
		return err
	}

	var done, failed, running int
	var durations []float64
	for _, a := range all {
		switch {
		case a.Status == models.Done:
			done++
		case a.Status == models.Failed:
			failed++
		}
		if !a.IsFinished() {
			running++
		}
		if a.StartedAt != nil && a.FinishedAt != nil {
			durations = append(durations, math.Max(0, a.FinishedAt.Sub(*a.StartedAt).Seconds()))
		}
	}

	average, longest := "—", "—"
	if len(durations) > 0 {
		var sum float64
		for _, d := range durations {
			sum += d
		}
		average = models.FormatSeconds(int(math.Round(sum / float64(len(durations)))))
		longest = models.FormatSeconds(int(slices.Max(durations)))
	}

	props["stats"] = []Stat{
		{"ユーザー", number(int64(userCount)) + " 人"},
		{"直近 7 日の新規登録", number(int64(newUsers)) + " 人"},
		{"公開中の曲", number(int64(published)) + " 曲"},
		{"下書き", number(int64(drafts)) + " 曲"},
	}
	props["analysisStats"] = []Stat{
		{"件数", number(int64(len(all))) + " 件"},
		{"成功", number(int64(done)) + " 件"},
		{"失敗", number(int64(failed)) + " 件"},
		{"待ち・解析中", number(int64(running)) + " 件"},
		{"平均解析時間", average},
		{"最長解析時間", longest},
	}

	return nil
}

// 解析の記録は 1 日で消えるので、残っている分（ほぼ直近 24 時間）をまとめて出す...
func analyses(r *web.Request, props inertia.Props) error {
	all, err := model.Query[models.AudioAnalysis]().With("user", "song").OrderByDesc("id").Get(r)
	if err != nil {
		return err
	}

	props["analyses"] = models.ViewAnalyses(all)
	props["running"] = slices.ContainsFunc(all, func(a models.AudioAnalysis) bool { return !a.IsFinished() })

	return nil
}

func users(r *web.Request, q string, props inertia.Props) error {
	q = strings.TrimSpace(q)
	like := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q) + "%"

	page, err := model.Query[models.User]().
		WithCount("songs", "audio_analyses").
		When(q != "", func(b *model.Builder[models.User]) *model.Builder[models.User] {
			return b.WhereGroup(func(w *model.Builder[models.User]) *model.Builder[models.User] {
				return w.WhereLike("name", like, false).OrWhereLike("email", like, false)
			})
		}).
		OrderByDesc("id").
		Paginate(r, r.Page(50))
	if err != nil {
		return err
	}

	props["users"] = page.Map[models.AdminUser](models.User.Admin).Appends(url.Values{"tab": {"users"}, "q": {q}})

	return nil
}

func songs(r *web.Request, q string, props inertia.Props) error {
	page, err := model.Query[models.Song]().
		With("artist", "user").
		Scope(models.Search(q)).
		Latest("created_at").
		OrderByDesc("id").
		Paginate(r, r.Page(50))
	if err != nil {
		return err
	}

	props["songs"] = page.Appends(url.Values{"tab": {"songs"}, "q": {q}})

	return nil
}

func number(n int64) string {
	s := []byte{}
	digits := []byte(strings.TrimPrefix(formatInt(n), "-"))
	for i, d := range digits {
		if i > 0 && (len(digits)-i)%3 == 0 {
			s = append(s, ',')
		}
		s = append(s, d)
	}
	if n < 0 {
		return "-" + string(s)
	}

	return string(s)
}

func formatInt(n int64) string {
	return strconv.FormatInt(n, 10)
}
