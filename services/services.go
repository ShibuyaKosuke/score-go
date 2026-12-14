package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

// Analyzer は音声からコードを解析するサーバー（analyzer/ の FastAPI）...
type Analyzer struct {
	URL string
	// DailyLimit は 1 人が 1 日に解析できる回数（再解析は数えない）...
	DailyLimit int
}

type Services struct {
	Analyzer Analyzer
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Analyzer: Analyzer{
			URL:        env.String("ANALYZER_URL", "http://127.0.0.1:8093"),
			DailyLimit: env.Int("ANALYZER_DAILY_LIMIT", 10),
		},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
