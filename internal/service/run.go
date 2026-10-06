package service

import (
	"context"
	"fmt"
	"time"

	"opengachacodes/internal/repository"
	"opengachacodes/internal/scraper"
)

// unseenExpiry is how long a code may go unreported by every source before it is treated as
// expired. Sources often drop dead codes instead of moving them to an expired list.
const unseenExpiry = 7 * 24 * time.Hour

type Runner struct {
	Store         repository.Store
	Sources       []scraper.Source
	SourceTimeout time.Duration
}

func (r Runner) Run(ctx context.Context) CollectionResult {
	result := CollectWithTimeout(ctx, r.Sources, r.SourceTimeout)
	if len(result.Codes) == 0 {
		return result
	}
	if err := r.Store.UpsertCodes(ctx, result.Codes); err != nil {
		result.Errors = append(result.Errors, SourceError{SourceID: "mongodb", Err: fmt.Errorf("persist codes: %w", err)})
		return result
	}
	if _, err := r.Store.ExpireUnseenCodes(ctx, r.reportingGames(result), time.Now().Add(-unseenExpiry)); err != nil {
		result.Errors = append(result.Errors, SourceError{SourceID: "mongodb", Err: err})
	}
	return result
}

// reportingGames lists games with at least one source that succeeded this run, so an outage
// across all of a game's sources never expires its codes.
func (r Runner) reportingGames(result CollectionResult) []string {
	failed := make(map[string]bool, len(result.Errors))
	for _, sourceErr := range result.Errors {
		failed[sourceErr.SourceID] = true
	}
	seen := make(map[string]bool)
	var games []string
	for _, source := range r.Sources {
		if game := source.GameSlug(); !failed[source.ID()] && !seen[game] {
			seen[game] = true
			games = append(games, game)
		}
	}
	return games
}
