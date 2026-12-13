package wikigg

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"opengachacodes/internal/domain"
)

var (
	codePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{4,64}$`)
	expiryTime  = regexp.MustCompile(`(?i)valid until:\s*([a-z]+ \d{1,2}, \d{4} \d{1,2}:\d{2})\s*\(PT\)`)
)

func parseHTML(page, sourceURL string, observedAt time.Time) ([]domain.CodeCandidate, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		return nil, fmt.Errorf("parse Wiki.gg HTML: %w", err)
	}
	pacific, err := time.LoadLocation("America/Los_Angeles")
	if err != nil {
		return nil, fmt.Errorf("load Pacific time zone: %w", err)
	}

	var candidates []domain.CodeCandidate
	section := domain.StatusUnknown
	doc.Find("h2, h3, table.wikitable").Each(func(_ int, element *goquery.Selection) {
		if goquery.NodeName(element) != "table" {
			switch strings.ToLower(strings.TrimSpace(element.Text())) {
			case "active":
				section = domain.StatusActive
			case "expired":
				section = domain.StatusExpired
			default:
				section = domain.StatusUnknown
			}
			return
		}
		columns := make(map[string]int)
		rows := element.Find("tr")
		rows.First().ChildrenFiltered("th").Each(func(i int, header *goquery.Selection) {
			columns[strings.ToLower(strings.TrimSpace(header.Text()))] = i
		})
		for _, name := range []string{"code", "server", "rewards", "duration"} {
			if _, ok := columns[name]; !ok {
				return
			}
		}
		rows.Each(func(_ int, row *goquery.Selection) {
			cells := row.ChildrenFiltered("td")
			if cells.Length() < len(columns) {
				return
			}
			server := strings.ToLower(strings.TrimSpace(cells.Eq(columns["server"]).Text()))
			if server != "all" && server != "global" {
				return
			}
			code := strings.TrimSpace(cells.Eq(columns["code"]).Find("code").First().Text())
			if !codePattern.MatchString(code) {
				return
			}
			duration := cells.Eq(columns["duration"])
			expires := expiration(duration.Text(), pacific)
			status := section
			if duration.HasClass("bg-old") || (expires != nil && !expires.After(observedAt)) {
				status = domain.StatusExpired
			} else if status == domain.StatusUnknown && duration.HasClass("bg-new") {
				status = domain.StatusActive
			}
			if status == domain.StatusUnknown {
				return
			}
			candidates = append(candidates, domain.CodeCandidate{
				GameSlug:   "wuwa",
				Code:       code,
				Region:     "global",
				Rewards:    parseRewards(cells.Eq(columns["rewards"])),
				Status:     status,
				ExpiresAt:  expires,
				SourceID:   "wuwa-wikigg",
				SourceURL:  sourceURL,
				Authority:  domain.AuthorityCommunity,
				ObservedAt: observedAt,
			})
		})
	})
	if len(candidates) == 0 {
		return nil, fmt.Errorf("no redemption codes found in Wiki.gg HTML")
	}
	return candidates, nil
}

func expiration(value string, pacific *time.Location) *time.Time {
	match := expiryTime.FindStringSubmatch(strings.Join(strings.Fields(value), " "))
	if match == nil {
		return nil
	}
	expires, err := time.ParseInLocation("January 2, 2006 15:04", match[1], pacific)
	if err != nil {
		return nil
	}
	expires = expires.UTC()
	return &expires
}

func parseRewards(cell *goquery.Selection) []string {
	var rewards []string
	cell.Find(".card-container").Each(func(_ int, card *goquery.Selection) {
		name := strings.TrimSpace(card.Find("img").First().AttrOr("alt", ""))
		if name == "" {
			return
		}
		if quantity := strings.TrimSpace(card.Find(".card-text").First().Text()); quantity != "" {
			name += " \u00d7" + strings.TrimPrefix(quantity, "x")
		}
		rewards = append(rewards, name)
	})
	return rewards
}
