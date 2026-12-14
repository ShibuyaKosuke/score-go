package routes

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/analysisretries"
	"app/handlers/artists"
	"app/handlers/artistsuggestions"
	"app/handlers/chordpreviews"
	"app/handlers/dashboard"
	"app/handlers/favorites"
	"app/handlers/fromaudio"
	"app/handlers/home"
	"app/handlers/notifications"
	"app/handlers/ranking"
	"app/handlers/revisionrestores"
	"app/handlers/setlists"
	"app/handlers/setlistsongs"
	"app/handlers/songrevisions"
	"app/handlers/songs"
	"app/handlers/songviewsettings"
	"app/handlers/viewersettings"
)

func songRoutes(route *routing.Router) {
	route = route.Where("song", routing.Number).
		Where("artist", routing.Number).
		Where("setlist", routing.Number).
		Where("revision", routing.Number).
		Where("analysis", routing.Number)

	route.Get("/", home.Show).Name("home")
	route.Get("/songs", songs.Index).Name("songs.index")
	route.Get("/ranking", ranking.Index).Name("ranking")
	route.Get("/artists", artists.Index).Name("artists.index")
	route.Get("/artists/{artist}", artists.Show).Name("artists.show")
	route.Get("/songs/{song}", songs.Show).Name("songs.show")
	route.Get("/songs/{song}/history", songrevisions.Index).Name("songs.history")
	route.Get("/songs/{song}/revisions/{revision}", songrevisions.Show).Name("songs.revisions.show")

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/songs/create", songs.Create).Name("songs.create")
		route.Get("/songs/from-audio", fromaudio.Show).Name("songs.from-audio")
		route.Post("/songs/from-audio", fromaudio.Store).
			Limits(web.Limits{Uploads: fromaudio.UploadLimit}).
			Timeout(10 * time.Minute).
			Name("songs.from-audio.store")
		route.Post("/audio-analyses/{analysis}/retry", analysisretries.Store).Name("audio-analyses.retry")
		route.Post("/songs", songs.Store).Name("songs.store")
		route.Get("/songs/{song}/edit", songs.Edit).Name("songs.edit")
		route.Put("/songs/{song}", songs.Update).Name("songs.update")
		route.Delete("/songs/{song}", songs.Destroy).Name("songs.destroy")
		route.Post("/songs/{song}/revisions/{revision}/restore", revisionrestores.Store).Name("songs.revisions.restore")
		route.Post("/chord-previews", chordpreviews.Store).Name("chord-previews.store")
		route.Get("/artist-suggestions", artistsuggestions.Index).Name("artist-suggestions.index")

		route.Post("/songs/{song}/favorite", favorites.Store).Name("favorites.store")
		route.Delete("/songs/{song}/favorite", favorites.Destroy).Name("favorites.destroy")
		route.Put("/songs/{song}/viewer-settings", songviewsettings.Update).Name("songs.viewer-settings.update")
		route.Put("/viewer-settings", viewersettings.Update).Name("viewer-settings.update")

		route.Get("/dashboard", dashboard.Show).Name("dashboard")
		route.Get("/admin", admin.Show).Name("admin")
		route.Post("/notifications/{notification}/read", notifications.Read).Name("notifications.read")
		route.Delete("/notifications", notifications.ReadAll).Name("notifications.read-all")
		route.Get("/setlists", setlists.Index).Name("setlists.index")
		route.Post("/setlists", setlists.Store).Name("setlists.store")
		route.Get("/setlists/{setlist}", setlists.Show).Name("setlists.show")
		route.Put("/setlists/{setlist}", setlists.Update).Name("setlists.update")
		route.Delete("/setlists/{setlist}", setlists.Destroy).Name("setlists.destroy")
		route.Post("/setlists/{setlist}/songs", setlistsongs.Store).Name("setlists.songs.store")
		route.Put("/setlists/{setlist}/songs/{song}", setlistsongs.Update).Name("setlists.songs.update")
		route.Delete("/setlists/{setlist}/songs/{song}", setlistsongs.Destroy).Name("setlists.songs.destroy")
	})
}
