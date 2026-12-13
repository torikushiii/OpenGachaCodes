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

var expiryTime = regexp.MustCompile(`(?i)expiry:\s*(\d{1,2}/\d{1,2}/\d{4} \d{1,2}:\d{2}) \(UTC\+8\)`)

func parseHTML(page, sourceURL string, observedAt time.Time) ([]domain.CodeCandidate, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		return nil, fmt.Errorf("parse Game8 HTML: %w", err)
	}
	var active, expired []domain.CodeCandidate
	status, parentStatus := domain.StatusUnknown, domain.StatusUnknown
	var activeTable, noActiveCodes bool

	// Track heading hierarchy so an expired h3 does not inherit its active h2's status.
	doc.Find("h2, h3, table.a-table").Each(func(_ int, element *goquery.Selection) {
		if name := goquery.NodeName(element); name == "h2" || name == "h3" {
			heading := strings.ToLower(cleanText(element.Text()))
			status = headingStatus(heading)
			if name == "h2" {
				parentStatus = status
			} else if status == domain.StatusUnknown {
				status = parentStatus
			}
			if status == domain.StatusActive && strings.Contains(heading, "no active") {
				noActiveCodes = true
			}
			return
		}
		if status == domain.StatusUnknown {
			return
		}
		headers := tableHeaders(element)
		codeColumn := findColumn(headers, "code")
		rewardColumn := findColumn(headers, "reward")
		if codeColumn < 0 || (status == domain.StatusActive && rewardColumn < 0) {
			return
		}
		if status == domain.StatusActive {
			activeTable = true
		}
		element.Find("tr").Each(func(_ int, row *goquery.Selection) {
			cells := row.ChildrenFiltered("td")
			if cells.Length() <= codeColumn || (status == domain.StatusActive && cells.Length() <= rewardColumn) {
				return
			}
			code, ok := cells.Eq(codeColumn).Find("input.a-clipboard__textInput").First().Attr("value")
			if !ok && status == domain.StatusExpired {
				code = cleanText(cells.Eq(codeColumn).Text())
			}
			code = strings.TrimSpace(code)
			if !looksLikeCode(code) {
				return
			}
			candidate := domain.CodeCandidate{
				GameSlug:   "petitplanet",
				Code:       code,
				Region:     "global",
				Status:     status,
				SourceID:   "petitplanet-game8",
				SourceURL:  sourceURL,
				Authority:  domain.AuthorityCommunity,
				ObservedAt: observedAt,
			}
			if status == domain.StatusActive {
				candidate.ExpiresAt = expiration(cleanText(cells.Eq(codeColumn).Text()))
				candidate.Rewards = parseRewards(cells.Eq(rewardColumn))
				active = append(active, candidate)
			} else {
				expired = append(expired, candidate)
			}
		})
	})

	// Prefer the active occurrence even when the expired table appears first.
	seen := make(map[string]bool)
	candidates := make([]domain.CodeCandidate, 0, len(active)+len(expired))
	for _, candidate := range append(active, expired...) {
		key := strings.ToUpper(candidate.Code)
		if !seen[key] {
			candidates = append(candidates, candidate)
			seen[key] = true
		}
	}
	if len(candidates) > 0 || (noActiveCodes && !activeTable) {
		return candidates, nil
	}
	if activeTable {
		return nil, fmt.Errorf("Game8 active table contains no valid codes")
	}
	return nil, fmt.Errorf("Game8 code table not found")
}

func headingStatus(heading string) domain.Status {
	if strings.Contains(heading, "expired") {
		return domain.StatusExpired
	}
	if strings.Contains(heading, "active") {
		return domain.StatusActive
	}
	return domain.StatusUnknown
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
	var text strings.Builder
	seen := make(map[string]bool)
	flush := func() {
		value := normalizeReward(cleanText(text.String()))
		text.Reset()
		if value != "" && !seen[value] {
			rewards = append(rewards, value)
			seen[value] = true
		}
	}
	// HTML whitespace is insignificant; only explicit line and block breaks split rewards.
	var walk func(*goquery.Selection)
	walk = func(node *goquery.Selection) {
		name := goquery.NodeName(node)
		if name == "#text" {
			text.WriteString(node.Text())
			return
		}
		if name == "script" || name == "style" {
			return
		}
		block := name == "br" || name == "div" || name == "li"
		if block {
			flush()
		}
		node.Contents().Each(func(_ int, child *goquery.Selection) { walk(child) })
		if block {
			flush()
		}
	}
	walk(cell)
	flush()
	return rewards
}

func normalizeReward(value string) string {
	value = strings.TrimLeft(value, " \u2022\u30fb")
	name, quantity := domain.SplitReward(value)
	if quantity == "" {
		return value
	}
	count, err := strconv.ParseUint(quantity, 10, 64)
	if err != nil {
		return value
	}
	digits := strconv.FormatUint(count, 10)
	for i := len(digits) - 3; i > 0; i -= 3 {
		digits = digits[:i] + "," + digits[i:]
	}
	return name + " \u00d7" + digits
}

func cleanText(value string) string {
	return strings.Join(strings.Fields(value), " ")
}

func looksLikeCode(code string) bool {
	if len(code) < 4 || len(code) > 64 || strings.ContainsAny(code, " \t\r\n") {
		return false
	}
	switch strings.ToLower(code) {
	case "expired", "copied", "code", "codes", "coupon", "coupons":
		return false
	}
	for _, r := range code {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' {
			return false
		}
	}
	return true
}

func expiration(text string) *time.Time {
	match := expiryTime.FindStringSubmatch(text)
	if match == nil {
		return nil
	}
	expires, err := time.ParseInLocation("1/2/2006 15:04", match[1], time.FixedZone("UTC+8", 8*60*60))
	if err != nil {
		return nil
	}
	expires = expires.UTC()
	return &expires
}
