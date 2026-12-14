package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000000_create_password_reset_tokens_table", Run: createPasswordResetTokensTable},
	{Name: "0001_01_01_000001_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000002_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000003_create_jobs_table", Run: createJobsTable},
	{Name: "2026_09_18_000001_create_artists_table", Run: createArtistsTable},
	{Name: "2026_09_18_000002_create_songs_table", Run: createSongsTable},
	{Name: "2026_09_18_000004_create_favorites_table", Run: createFavoritesTable},
	{Name: "2026_09_18_000003_create_audio_analyses_table", Run: createAudioAnalysesTable},
	{Name: "2026_09_27_000002_create_song_view_settings_table", Run: createSongViewSettingsTable},
	{Name: "2026_09_28_000002_create_song_revisions_table", Run: createSongRevisionsTable},
	{Name: "2026_09_28_000003_create_social_accounts_table", Run: createSocialAccountsTable},
	{Name: "2026_09_28_132957_create_notifications_table", Run: createNotificationsTable},
	{Name: "2026_10_09_000002_create_setlists_table", Run: createSetlistsTable},
	{Name: "2026_10_09_000003_create_setlist_song_table", Run: createSetlistSongTable},
}
