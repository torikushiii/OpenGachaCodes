package game8

import (
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"opengachacodes/internal/domain"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func parseHTML(page, url string, observed time.Time) ([]domain.CodeCandidate, error) {
	doc, e := goquery.NewDocumentFromReader(strings.NewReader(page))
	if e != nil {
		return nil, fmt.Errorf("parse Game8 HTML: %w", e)
	}
	out, activeErr := activeCandidates(doc, url, observed)
	out = dedupe(append(out, expiredCandidates(doc, url, observed)...))
	if len(out) == 0 {
		return nil, activeErr
	}
	return out, nil
}

// activeCandidates parses every qualifying table of the first heading section
// that mentions active codes, falling back to the first qualifying table of the
// page when that section yields no codes.
func activeCandidates(doc *goquery.Document, url string, observed time.Time) ([]domain.CodeCandidate, error) {
	section, fallback := activeTables(doc)
	out := parseTables(section, url, observed)
	if len(out) == 0 {
		out = parseTables(fallback, url, observed)
	}
	if len(out) == 0 {
		if len(section) == 0 && len(fallback) == 0 {
			return nil, fmt.Errorf("Game8 active code table not found")
		}
		return nil, fmt.Errorf("Game8 active table contains no valid codes")
	}
	return out, nil
}

// parseTables reads the code rows of the given active tables.
func parseTables(tables []*goquery.Selection, url string, observed time.Time) []domain.CodeCandidate {
	var out []domain.CodeCandidate
	for _, table := range tables {
		headers := tableHeaders(table)
		cc := findColumn(headers, "redeem code", "code")
		rc := findColumn(headers, "reward")
		sc := findColumn(headers, "server", "region")
		table.Find("tr").Each(func(_ int, row *goquery.Selection) {
			cells := row.Find("td")
			if cells.Length() <= cc || cells.Length() <= rc {
				return
			}
			input, ok := cells.Eq(cc).Find("input.a-clipboard__textInput").First().Attr("value")
			code := strings.TrimSpace(input)
			if !ok || !looksLikeCode(code) {
				return
			}
			if sc >= 0 && cells.Length() > sc && isChina(cells.Eq(sc).Text()) {
				return
			}
			out = append(out, domain.CodeCandidate{GameSlug: "starrail", Code: code, Rewards: parseRewards(cells.Eq(rc)), Region: "global", Status: domain.StatusActive, SourceID: "starrail-game8", SourceURL: url, Authority: domain.AuthorityCommunity, ObservedAt: observed})
		})
	}
	return out
}

// expiredCandidates parses every code table inside an expired h2 section,
// including tables nested under its h3 subsections.
func expiredCandidates(doc *goquery.Document, url string, observed time.Time) []domain.CodeCandidate {
	var out []domain.CodeCandidate
	doc.Find("h2").Each(func(_ int, heading *goquery.Selection) {
		if !strings.Contains(strings.ToLower(clean(heading.Text())), "expired") {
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
				if !looksLikeCode(code) || noiseCode(code) {
					return
				}
				out = append(out, domain.CodeCandidate{GameSlug: "starrail", Code: code, Region: "global", Status: domain.StatusExpired, SourceID: "starrail-game8", SourceURL: url, Authority: domain.AuthorityCommunity, ObservedAt: observed})
			})
		})
	})
	return out
}

// activeTables returns the qualifying code tables of the first heading section
// whose text mentions active codes, plus the fallback tables used when that
// section yields no codes: the first qualifying table of a heading that is not
// about expired or livestream codes.
func activeTables(doc *goquery.Document) (section, fallback []*goquery.Selection) {
	doc.Find("h2, h3").EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		low := strings.ToLower(clean(heading.Text()))
		if !strings.Contains(low, "active") || strings.Contains(low, "expired") {
			return true
		}
		if found := qualifyingTables(heading.NextUntil(sectionStop(heading))); len(found) > 0 {
			section = found
			return false
		}
		return true
	})
	doc.Find("h2, h3").EachWithBreak(func(_ int, heading *goquery.Selection) bool {
		low := strings.ToLower(clean(heading.Text()))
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

// qualifyingTables keeps the tables that carry both a code and a reward column.
func qualifyingTables(siblings *goquery.Selection) []*goquery.Selection {
	var tables []*goquery.Selection
	siblings.Filter("table.a-table").Each(func(_ int, table *goquery.Selection) {
		h := tableHeaders(table)
		if findColumn(h, "redeem code", "code") < 0 || findColumn(h, "reward") < 0 {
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
	if v, ok := row.Find("input.a-clipboard__textInput").First().Attr("value"); ok {
		if v = strings.TrimSpace(v); v != "" {
			return v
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

// noiseCode rejects the button labels that some expired tables use as text.
func noiseCode(code string) bool {
	switch strings.ToLower(code) {
	case "expired", "copied":
		return true
	default:
		return false
	}
}

// dedupe drops repeated codes, keeping the first occurrence so an active code
// always wins over the same code listed as expired.
func dedupe(candidates []domain.CodeCandidate) []domain.CodeCandidate {
	seen := map[string]bool{}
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
func tableHeaders(t *goquery.Selection) []string {
	var h []string
	t.Find("tr").First().Find("th,td").Each(func(_ int, c *goquery.Selection) { h = append(h, strings.ToLower(clean(c.Text()))) })
	return h
}
func findColumn(h []string, terms ...string) int {
	for i, v := range h {
		for _, term := range terms {
			if strings.Contains(v, term) {
				return i
			}
		}
	}
	return -1
}
func parseRewards(c *goquery.Selection) []string {
	var out []string
	seen := map[string]bool{}
	c.Find("div.align").Each(func(_ int, r *goquery.Selection) {
		v := normalize(clean(r.Text()))
		if v != "" && !seen[v] {
			out = append(out, v)
			seen[v] = true
		}
	})
	if len(out) == 0 {
		if v := normalize(clean(c.Text())); v != "" {
			out = []string{v}
		}
	}
	return out
}
func normalize(v string) string {
	v = clean(v)
	i := strings.LastIndex(v, " x")
	if i < 1 {
		return v
	}
	n, e := strconv.ParseUint(strings.ReplaceAll(strings.TrimSpace(v[i+2:]), ",", ""), 10, 64)
	if e != nil {
		return v
	}
	return v[:i] + " ×" + format(n)
}
func format(n uint64) string {
	d := strconv.FormatUint(n, 10)
	for i := len(d) - 3; i > 0; i -= 3 {
		d = d[:i] + "," + d[i:]
	}
	return d
}
func clean(v string) string { return strings.Join(strings.Fields(v), " ") }
func looksLikeCode(v string) bool {
	if len(v) < 4 || len(v) > 64 || strings.ContainsAny(v, " \t\r\n") {
		return false
	}
	for _, r := range v {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' {
			return false
		}
	}
	return true
}
func isChina(v string) bool {
	v = strings.ToLower(clean(v))
	return v == "cn" || v == "china" || strings.Contains(v, "china")
}
