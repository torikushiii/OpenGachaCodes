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

func TestParseHTMLUsesOnlyActiveTableAndFiltersChina(t *testing.T) {
	html := `<h3 id="hm_1">Active</h3><table class="a-table"><tr><th>Redeem Code</th><th>Reward</th><th>Server</th></tr><tr><td><input class="a-clipboard__textInput" value="STAR1234"></td><td><div class="align">Stellar Jade x 50</div></td><td>Global</td></tr><tr><td><input class="a-clipboard__textInput" value="CN1234"></td><td>Credit x 1</td><td>China</td></tr></table><h3>Expired</h3><table class="a-table"><tr><th>Code</th><th>Reward</th></tr><tr><td><input class="a-clipboard__textInput" value="DECOY123"></td><td>Credit x 1</td></tr></table>`
	got, e := parseHTML(html, "test", time.Now())
	if e != nil || len(got) != 1 || got[0].Code != "STAR1234" || !strings.Contains(got[0].Rewards[0], "×50") {
		t.Fatalf("got=%+v err=%v", got, e)
	}
}

func TestParseHTMLFixture(t *testing.T) {
	page, err := os.ReadFile("testdata/codes_page.html")
	if err != nil {
		t.Fatal(err)
	}
	observedAt := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	candidates, err := parseHTML(string(page), "https://game8.co/games/Honkai-Star-Rail/archives/1", observedAt)
	if err != nil {
		t.Fatal(err)
	}
	active, expired := splitByStatus(t, candidates)
	wantActive := []string{"CREATIONNYMPH", "FAREWELL", "IFYOUAREREADINGTHIS", "OMEGA", "PEARLAPPRAISE", "STARRAILGIFT"}
	if !reflect.DeepEqual(active, wantActive) {
		t.Fatalf("active=%v want=%v", active, wantActive)
	}
	assertContains(t, expired, "MALSV2F247FP", "7S4AD2X35NE3", "STARRAILFATE2026")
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
