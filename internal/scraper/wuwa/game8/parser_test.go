package game8

import (
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"opengachacodes/internal/domain"
)

// Used to assert that every table of the hardcoded h2#hl_1 section was read;
// the active section is now the first heading that announces active codes, so
// the Collaboration table no longer counts and the expired table now does.
func TestParseHTMLUsesActiveHeadingSection(t *testing.T) {
	now := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	page := `<h2 id="hl_1">Wuthering Waves Codes</h2><h3 id="hm_1">Collaboration</h3><table class="a-table"><tr><th>Code</th></tr><tr><td><input class="a-clipboard__textInput" value="COLLAB123"><b>Expiry:</b> August 19, 2026<div class="align">Livery x1</div></td></tr></table><h3 id="hm_2">All Active Codes</h3><table class="a-table"><tr><th>Codes</th></tr><tr><td><input class="a-clipboard__textInput" value="WUTHERINGGIFT"><div class="align">Astrite x50</div><div class="align">Shell Credit x15000</div></td></tr></table><h2 id="hl_4">Expired</h2><table class="a-table"><tr><th>Codes</th></tr><tr><td><input class="a-clipboard__textInput" value="OLDCODE"><div class="align">Astrite x1</div></td></tr></table>`
	candidates, err := parseHTML(page, "test", now)
	if err != nil || len(candidates) != 2 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	if candidates[0].Code != "WUTHERINGGIFT" || candidates[0].GameSlug != "wuwa" || candidates[0].Status != domain.StatusActive {
		t.Fatalf("candidate=%+v", candidates[0])
	}
	if candidates[0].Rewards[1] != "Shell Credit ×15,000" {
		t.Fatalf("rewards=%+v", candidates[0].Rewards)
	}
	if candidates[1].Code != "OLDCODE" || candidates[1].Status != domain.StatusExpired {
		t.Fatalf("candidate=%+v", candidates[1])
	}
	if candidates[1].Rewards != nil || candidates[1].ExpiresAt != nil {
		t.Fatalf("candidate=%+v", candidates[1])
	}
}

func TestParseHTMLFixture(t *testing.T) {
	page, err := os.ReadFile("testdata/codes_page.html")
	if err != nil {
		t.Fatal(err)
	}
	observedAt := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	candidates, err := parseHTML(string(page), "https://game8.co/games/Wuthering-Waves/archives/1", observedAt)
	if err != nil {
		t.Fatal(err)
	}
	active, expired := splitByStatus(t, candidates)
	if want := []string{"WUTHERINGGIFT"}; !reflect.DeepEqual(active, want) {
		t.Fatalf("active=%v want=%v", active, want)
	}
	assertContains(t, expired, "FALLINGSANCTUM", "HEARTOFSWORD", "JOURNEYWELL")
	// The Add-Ons tables under the expired heading are not code tables.
	for _, candidate := range candidates {
		if strings.EqualFold(candidate.Code, "Echo") || strings.EqualFold(candidate.Code, "Waking") {
			t.Errorf("add-on table emitted as a code: %+v", candidate)
		}
	}
}

// splitByStatus returns the sorted active and expired code lists, and fails on
// expired candidates that still carry rewards or an expiry date.
func splitByStatus(t *testing.T, candidates []domain.CodeCandidate) (active, expired []string) {
	t.Helper()
	seen := make(map[string]bool, len(candidates))
	for _, candidate := range candidates {
		key := strings.ToUpper(candidate.Code)
		if seen[key] {
			t.Fatalf("duplicate candidate %q", candidate.Code)
		}
		seen[key] = true
		if candidate.Status == domain.StatusExpired {
			if candidate.Rewards != nil || candidate.ExpiresAt != nil {
				t.Fatalf("expired candidate keeps rewards or expiry: %+v", candidate)
			}
			expired = append(expired, candidate.Code)
			continue
		}
		active = append(active, candidate.Code)
	}
	sort.Strings(active)
	sort.Strings(expired)
	return active, expired
}

func assertContains(t *testing.T, codes []string, want ...string) {
	t.Helper()
	for _, code := range want {
		found := false
		for _, candidate := range codes {
			if candidate == code {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("expired codes %v missing %q", codes, code)
		}
	}
}
