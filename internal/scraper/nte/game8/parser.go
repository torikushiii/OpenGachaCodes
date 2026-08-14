package game8

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/PuerkitoBio/goquery"
	"opengachacodes/internal/domain"
)

var expiryDate = regexp.MustCompile(`(?i)expiry date:\s*(\d{1,2}/\d{1,2}/\d{4})`)

func parseHTML(page, sourceURL string, observedAt time.Time) ([]domain.CodeCandidate, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		return nil, fmt.Errorf("parse Game8 HTML: %w", err)
	}
	var table *goquery.Selection
	var codeColumn, rewardColumn int
	found := false
	doc.Find("h2, h3").Each(func(_ int, heading *goquery.Selection) {
		if found {
			return
		}
		low := strings.ToLower(cleanText(heading.Text()))
		if strings.Contains(low, "expired") || strings.Contains(low, "livestream") {
			return
		}
		t := heading.NextUntil("h2,h3").Filter("table.a-table").First()
		if t.Length() == 0 {
			return
		}
		h := tableHeaders(t)
		c := findColumn(h, "redeem code", "code")
		r := findColumn(h, "reward")
		if c < 0 || r < 0 {
			return
		}
		table, codeColumn, rewardColumn, found = t, c, r, true
	})
	if !found {
		return nil, fmt.Errorf("Game8 active code table not found")
	}

	var candidates []domain.CodeCandidate
	table.Find("tr").Each(func(_ int, row *goquery.Selection) {
		cells := row.Find("td")
		if cells.Length() <= codeColumn || cells.Length() <= rewardColumn {
			return
		}
		code, ok := cells.Eq(codeColumn).Find("input.a-clipboard__textInput").First().Attr("value")
		code = strings.TrimSpace(code)
		if !ok || !looksLikeCode(code) {
			return
		}
		candidates = append(candidates, domain.CodeCandidate{
			GameSlug:   "nte",
			Code:       code,
			Rewards:    parseRewards(cells.Eq(rewardColumn)),
			Region:     "global",
			Status:     domain.StatusActive,
			ExpiresAt:  expiration(cells.Eq(codeColumn).Text(), observedAt),
			SourceID:   "nte-game8",
			SourceURL:  sourceURL,
			Authority:  domain.AuthorityCommunity,
			ObservedAt: observedAt,
		})
	})
	if len(candidates) == 0 {
		return nil, fmt.Errorf("Game8 active table contains no valid codes")
	}
	return candidates, nil
}

func tableHeaders(table *goquery.Selection) []string {
	var headers []string
	table.Find("tr").First().Find("th,td").Each(func(_ int, cell *goquery.Selection) {
		headers = append(headers, strings.ToLower(cleanText(cell.Text())))
	})
	return headers
}

func findColumn(headers []string, terms ...string) int {
	for i, header := range headers {
		for _, term := range terms {
			if strings.Contains(header, term) {
				return i
			}
		}
	}
	return -1
}

func parseRewards(cell *goquery.Selection) []string {
	var rewards []string
	seen := make(map[string]bool)
	cell.Find("div.align").Each(func(_ int, reward *goquery.Selection) {
		value := strings.TrimSpace(strings.TrimPrefix(cleanText(reward.Text()), "・"))
		value = normalizeReward(value)
		if value != "" && !seen[value] {
			rewards = append(rewards, value)
			seen[value] = true
		}
	})
	if len(rewards) == 0 {
		if value := strings.TrimSpace(strings.TrimPrefix(cleanText(cell.Text()), "・")); value != "" {
			rewards = append(rewards, normalizeReward(value))
		}
	}
	return rewards
}

func expiration(value string, now time.Time) *time.Time {
	cleaned := cleanText(value)
	if strings.Contains(strings.ToLower(cleaned), "still active") {
		return nil
	}
	match := expiryDate.FindStringSubmatch(cleaned)
	if len(match) < 2 {
		return nil
	}
	parsed, err := time.ParseInLocation("1/2/2006", match[1], now.Location())
	if err != nil {
		return nil
	}
	parsed = parsed.UTC()
	return &parsed
}

func normalizeReward(value string) string {
	index := strings.LastIndex(value, " x")
	if index < 1 {
		return value
	}
	quantity, err := strconv.ParseUint(strings.ReplaceAll(value[index+2:], ",", ""), 10, 64)
	if err != nil {
		return value
	}
	return value[:index] + " ×" + formatQuantity(quantity)
}

func formatQuantity(quantity uint64) string {
	digits := strconv.FormatUint(quantity, 10)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}
	return digits
}

func cleanText(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func looksLikeCode(code string) bool {
	if len(code) < 4 || len(code) > 64 || strings.ContainsAny(code, " \t\r\n") {
		return false
	}
	for _, r := range code {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' {
			return false
		}
	}
	return true
}
