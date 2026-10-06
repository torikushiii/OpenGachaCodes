package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"opengachacodes/internal/domain"
	"opengachacodes/internal/scraper"
)

type SourceError struct {
	SourceID string
	Err      error
}

type CollectionResult struct {
	Codes  []domain.Code
	Errors []SourceError
}

func Collect(ctx context.Context, sources []scraper.Source) CollectionResult {
	return CollectWithTimeout(ctx, sources, 0)
}

func CollectWithTimeout(ctx context.Context, sources []scraper.Source, timeout time.Duration) CollectionResult {
	result := CollectionResult{}
	merged := make(map[string]*domain.Code)
	reports := make(map[*domain.Code][]rewardReport)

	for _, source := range sources {
		sourceCtx := ctx
		cancel := func() {}
		if timeout > 0 {
			sourceCtx, cancel = context.WithTimeout(ctx, timeout)
		}
		candidates, err := source.Collect(sourceCtx)
		cancel()
		if err != nil {
			result.Errors = append(result.Errors, SourceError{SourceID: source.ID(), Err: err})
			continue
		}
		for _, candidate := range candidates {
			if code := mergeCandidate(merged, candidate); code != nil {
				reports[code] = append(reports[code], rewardReport{official: candidate.Authority == domain.AuthorityOfficial, rewards: candidate.Rewards})
			}
		}
	}

	for _, code := range merged {
		code.Rewards = resolveRewards(reports[code])
		sort.Strings(code.Rewards)
		sort.Slice(code.Sources, func(i, j int) bool { return code.Sources[i].SourceID < code.Sources[j].SourceID })
		result.Codes = append(result.Codes, *code)
	}
	sort.Slice(result.Codes, func(i, j int) bool {
		return result.Codes[i].CanonicalCode < result.Codes[j].CanonicalCode
	})
	return result
}

// mergeCandidate folds candidate into its merged code and returns that code, or nil when the
// candidate is unusable. Rewards are resolved separately once every source has reported.
func mergeCandidate(merged map[string]*domain.Code, candidate domain.CodeCandidate) *domain.Code {
	canonical := strings.ToUpper(strings.TrimSpace(candidate.Code))
	if canonical == "" || candidate.GameSlug == "" {
		return nil
	}
	region := strings.ToLower(strings.TrimSpace(candidate.Region))
	if region == "" {
		region = "global"
	}
	key := fmt.Sprintf("%s\x00%s\x00%s", candidate.GameSlug, canonical, region)
	code, exists := merged[key]
	if !exists {
		status := candidate.Status
		if status == "" {
			status = domain.StatusUnknown
		}
		code = &domain.Code{
			GameSlug:      candidate.GameSlug,
			Code:          strings.TrimSpace(candidate.Code),
			CanonicalCode: canonical,
			Region:        region,
			Status:        status,
			ExpiresAt:     candidate.ExpiresAt,
		}
		merged[key] = code
	}
	mergeAttribution(code, candidate)
	// A community source reporting expired overrides other community reports; see the
	// matching rule in the repository's mergeCode.
	communityExpired := candidate.Status == domain.StatusExpired && !hasOfficialSource(code.Sources)
	if candidate.Authority == domain.AuthorityOfficial || code.Status == domain.StatusUnknown || communityExpired {
		if candidate.Status != "" {
			code.Status = candidate.Status
		}
		if candidate.ExpiresAt != nil {
			code.ExpiresAt = candidate.ExpiresAt
		}
	}
	return code
}

func hasOfficialSource(sources []domain.SourceAttribution) bool {
	for _, source := range sources {
		if source.Authority == domain.AuthorityOfficial {
			return true
		}
	}
	return false
}

type rewardReport struct {
	official bool
	rewards  []string
}

type rewardList struct {
	rewards  []string
	votes    int
	official bool
}

// resolveRewards picks one source's reward list as a whole rather than mixing items, because
// sources that disagree usually do so wholesale (e.g. two codes' rewards swapped), and a blend
// of both lists matches neither. Lists are compared after normalizing quantities. An official
// list wins, then the list most sources agree on, then the earliest source's.
func resolveRewards(reports []rewardReport) []string {
	var lists []*rewardList
	byKey := make(map[string]*rewardList)
	for _, report := range reports {
		rewards, key := normalizeRewards(report.rewards)
		if len(rewards) == 0 {
			continue
		}
		list, exists := byKey[key]
		if !exists {
			list = &rewardList{rewards: rewards}
			byKey[key] = list
			lists = append(lists, list)
		}
		list.votes++
		list.official = list.official || report.official
	}
	if len(lists) == 0 {
		return nil
	}

	best := lists[0]
	for _, list := range lists[1:] {
		if list.official != best.official {
			if list.official {
				best = list
			}
		} else if list.votes > best.votes {
			best = list
		}
	}
	return best.rewards
}

// normalizeRewards rewrites rewards as "Name ×N" without thousands separators, drops duplicate
// items, and returns them with a case-insensitive key identifying the list's contents.
func normalizeRewards(values []string) ([]string, string) {
	var rewards []string
	seen := make(map[string]bool)
	for _, value := range values {
		name, quantity := domain.SplitReward(value)
		if name == "" {
			continue
		}
		reward := name
		if quantity != "" {
			reward += " ×" + quantity
		}
		if key := strings.ToLower(reward); !seen[key] {
			seen[key] = true
			rewards = append(rewards, reward)
		}
	}
	sort.Strings(rewards)
	return rewards, strings.ToLower(strings.Join(rewards, "\x00"))
}

func mergeAttribution(code *domain.Code, candidate domain.CodeCandidate) {
	for i := range code.Sources {
		if code.Sources[i].SourceID != candidate.SourceID {
			continue
		}
		if candidate.ObservedAt.Before(code.Sources[i].FirstSeen) {
			code.Sources[i].FirstSeen = candidate.ObservedAt
		}
		if candidate.ObservedAt.After(code.Sources[i].LastSeen) {
			code.Sources[i].LastSeen = candidate.ObservedAt
			code.Sources[i].RevisionID = candidate.RevisionID
			if candidate.Status != "" {
				code.Sources[i].Status = candidate.Status
			}
			if candidate.ExpiresAt != nil {
				code.Sources[i].ExpiresAt = candidate.ExpiresAt
			}
		}
		return
	}
	code.Sources = append(code.Sources, domain.SourceAttribution{
		SourceID:   candidate.SourceID,
		SourceURL:  candidate.SourceURL,
		Authority:  candidate.Authority,
		Status:     candidate.Status,
		ExpiresAt:  candidate.ExpiresAt,
		FirstSeen:  candidate.ObservedAt,
		LastSeen:   candidate.ObservedAt,
		RevisionID: candidate.RevisionID,
	})
}
