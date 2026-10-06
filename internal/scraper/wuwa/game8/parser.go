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

var expiryDate = regexp.MustCompile(`(?i)expiry:\s*([A-Za-z]+\s+\d{1,2},\s*\d{4})`)

func parseHTML(page, sourceURL string, observedAt time.Time) ([]domain.CodeCandidate, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page))
	if err != nil {
		return nil, fmt.Errorf("parse Game8 HTML: %w", err)
	}
	active, activeErr := activeCandidates(doc, sourceURL, observedAt)
	candidates := dedupeCandidates(append(active, expiredCandidates(doc, sourceURL, observedAt)...))
	if len(candidates) == 0 {
		return nil, activeErr
	}
	return candidates, nil
}

// activeCandidates parses every code table of the first heading section that
// mentions active codes, falling back to the first table with redeem codes when
// that section yields no codes.
func activeCandidates(doc *goquery.Document, sourceURL string, observedAt time.Time) ([]domain.CodeCandidate, error) {
	section, fallback := activeTables(doc)
	candidates := parseTables(section, sourceURL, observedAt)
	if len(candidates) == 0 {
		candidates = parseTables(fallback, sourceURL, observedAt)
	}
	if len(candidates) == 0 {
		if len(section) == 0 && len(fallback) == 0 {
			if activeHeading(doc).Length() == 0 {
				return nil, fmt.Errorf("Game8 active code section not found")
			}
			return nil, fmt.Errorf("Game8 active code tables not found")
		}
		return nil, fmt.Errorf("Game8 active section contains no valid codes")
	}
	return candidates, nil
}

// parseTables reads the code rows of the given active tables.
func parseTables(tables []*goquery.Selection, sourceURL string, observedAt time.Time) []domain.CodeCandidate {
	var candidates []domain.CodeCandidate
	for _, table := range tables {
		table.Find("input.a-clipboard__textInput").Each(func(_ int, input *goquery.Selection) {
			code, ok := input.Attr("value")
			code = strings.TrimSpace(code)
			if !ok || !looksLikeCode(code) {
				return
			}
			cell := input.Closest("td")
			status, expiresAt := expiration(cell.Text(), observedAt)
			candidates = append(candidates, domain.CodeCandidate{
				GameSlug:   "wuwa",
				Code:       code,
				Rewards:    parseRewards(cell),
				Region:     "global",
				Status:     status,
				ExpiresAt:  expiresAt,
				SourceID:   "wuwa-game8",
				SourceURL:  sourceURL,
				Authority:  domain.AuthorityCommunity,
				ObservedAt: observedAt,
			})
		})
	}
	return candidates
}

// expiredCandidates parses every code table inside an expired h2 section,
// including tables nested under its h3 subsections.
func expiredCandidates(doc *goquery.Document, sourceURL string, observedAt time.Time) []domain.CodeCandidate {
	var candidates []domain.CodeCandidate
	doc.Find("h2").Each(func(_ int, heading *goquery.Selection) {
		if !strings.Contains(strings.ToLower(cleanText(heading.Text())), "expired") {
			return
		}
		heading.NextUntil("h2").Filter("table.a-table").Each(func(_ int, table *goquery.Selection) {
			// Skip tables that do not announce a code column, such as the
			// add-on tables nested in wuwa's expired section.
			if findColumn(tableHeaders(table), "code") < 0 {
				return
			}
			table.Find("tr").Each(func(_ int, row *goquery.Selection) {
				code := expiredCode(row)
				if !looksLikeCode(code) || isNoiseCode(code) {
					return
				}
				candidates = append(candidates, domain.CodeCandidate{
					GameSlug:   "wuwa",
					Code:       code,
					Region:     "global",
					Status:     domain.StatusExpired,
					SourceID:   "wuwa-game8",
					SourceURL:  sourceURL,
					Authority:  domain.AuthorityCommunity,
					ObservedAt: observedAt,
				})
			})
		})
	})
	return candidates
}

// activeHeading returns the first heading that announces active codes.
func activeHeading(doc *goquery.Document) *goquery.Selection {
	var heading *goquery.Selection
	doc.Find("h2, h3").EachWithBreak(func(_ int, candidate *goquery.Selection) bool {
		low := strings.ToLower(cleanText(candidate.Text()))
		if strings.Contains(low, "active") && !strings.Contains(low, "expired") {
			heading = candidate
			return false
		}
		return true
	})
	return heading
}

// activeTables returns the code tables of the first heading section whose text
// mentions active codes, plus the fallback tables used when that section yields
// no codes: the first table with redeem codes under a heading that is not about
// expired or livestream codes.
func activeTables(doc *goquery.Document) (section, fallback []*goquery.Selection) {
	if heading := activeHeading(doc); heading != nil {
		section = qualifyingTables(heading.NextUntil(sectionStop(heading)))
	}
	doc.Find("h2, h3").EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		low := strings.ToLower(cleanText(heading.Text()))
		if strings.Contains(low, "expired") || strings.Contains(low, "livestream") {
			return true
		}
		if found := qualifyingTables(heading.NextUntil("h2,h3")); len(found) > 0 {
			fallback = found[:1]
			return false
		}
		return true
	})
	return section, fallback
}

// qualifyingTables keeps the tables that carry at least one redeem code input.
func qualifyingTables(siblings *goquery.Selection) []*goquery.Selection {
	var tables []*goquery.Selection
	siblings.Filter("table.a-table").Each(func(_ int, table *goquery.Selection) {
		if table.Find("input.a-clipboard__textInput").Length() == 0 {
			return
		}
		tables = append(tables, table)
	})
	return tables
}

// sectionStop returns the selector that ends a heading's section: an h2 owns
// everything up to the next h2, an h3 everything up to the next h2 or h3.
func sectionStop(heading *goquery.Selection) string {
	if goquery.NodeName(heading) == "h2" {
		return "h2"
	}
	return "h2,h3"
}

// expiredCode reads a row's code from its clipboard input, falling back to the
// first token of the first cell.
func expiredCode(row *goquery.Selection) string {
	if code, ok := row.Find("input.a-clipboard__textInput").First().Attr("value"); ok {
		if code = strings.TrimSpace(code); code != "" {
			return code
		}
	}
	cells := row.Find("td")
	if cells.Length() == 0 {
		return ""
	}
	fields := strings.Fields(cells.First().Text())
	if len(fields) == 0 {
		return ""
	}
	return strings.TrimSuffix(fields[0], ":")
}

// isNoiseCode rejects the button labels that some expired tables use as text.
func isNoiseCode(code string) bool {
	switch strings.ToLower(code) {
	case "expired", "copied":
		return true
	default:
		return false
	}
}

// dedupeCandidates drops repeated codes, keeping the first occurrence so an
// active code always wins over the same code listed as expired.
func dedupeCandidates(candidates []domain.CodeCandidate) []domain.CodeCandidate {
	seen := make(map[string]bool, len(candidates))
	unique := candidates[:0]
	for _, candidate := range candidates {
		key := strings.ToUpper(candidate.Code)
		if seen[key] {
			continue
		}
		seen[key] = true
		unique = append(unique, candidate)
	}
	return unique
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
		value := normalizeReward(cleanText(reward.Text()))
		if value != "" && !seen[value] {
			rewards = append(rewards, value)
			seen[value] = true
		}
	})
	return rewards
}

func expiration(value string, now time.Time) (domain.Status, *time.Time) {
	match := expiryDate.FindStringSubmatch(cleanText(value))
	if len(match) < 2 {
		return domain.StatusActive, nil
	}
	parsed, err := time.ParseInLocation("January 2, 2006", match[1], now.Location())
	if err != nil {
		return domain.StatusActive, nil
	}
	parsed = parsed.UTC()
	if !parsed.After(now) {
		return domain.StatusExpired, &parsed
	}
	return domain.StatusActive, &parsed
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
