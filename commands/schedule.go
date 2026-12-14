package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/actions"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	// 解析の記録と残った音声は 1 日で消す（下書きは残る）...
	s.Call("prune-audio-analyses", actions.PruneAnalyses).Hourly()
}
