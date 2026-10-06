package repository

import (
	"context"
	"time"

	"opengachacodes/internal/domain"
)

type Store interface {
	EnsureGames(context.Context, []domain.Game) error
	ListGames(context.Context) ([]domain.Game, error)
	GameExists(context.Context, string) (bool, error)
	UpsertCodes(context.Context, []domain.Code) error
	// ExpireUnseenCodes marks codes of the given games expired when no source has reported them
	// since cutoff, and returns how many codes changed.
	ExpireUnseenCodes(ctx context.Context, gameSlugs []string, cutoff time.Time) (int64, error)
	ListActiveCodes(context.Context, string, time.Time) ([]domain.Code, error)
}
