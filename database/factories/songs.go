package factories

import (
	"fmt"

	"go.laravel.com/factory"

	"app/models"
)

var Artist = factory.New(func(fake *factory.Faker) models.Artist {
	return models.Artist{Name: fmt.Sprintf("%s %d", fake.Word(), fake.Number(1, 1_000_000_000))}
})

var Song = factory.New(func(fake *factory.Faker) models.Song {
	published := true

	return models.Song{
		Title:       fake.Sentence(),
		Body:        "{c:Aメロ}\n[C]歌詞の[G]途中に[Am]コードを[F]書きます",
		IsPublished: &published,
	}
}).For("user", User).For("artist", Artist)

// Draft は下書き（投稿者にだけ見える）...
func Draft(_ *factory.Faker, song *models.Song) {
	published := false
	song.IsPublished = &published
}

// Setlist は UserID を上書きで渡す（モデルに user リレーションが無いため）...
var Setlist = factory.New(func(fake *factory.Faker) models.Setlist {
	return models.Setlist{Name: fake.Words(2)}
})

// Admin は管理者...
func Admin(_ *factory.Faker, user *models.User) {
	user.IsAdmin = true
}

var SocialAccount = factory.New(func(fake *factory.Faker) models.SocialAccount {
	return models.SocialAccount{Provider: models.Google, ProviderUserID: fake.UUID()}
})

// DraftOverride は Draft を上書き関数として使うとき（ファクトリを通さず作る曲など）...
func DraftOverride(song *models.Song) {
	Draft(nil, song)
}
