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

func TestParseHTMLUsesOnlyActiveTable(t *testing.T) {
	page := `<h3 id="hm_1">All ZZZ Codes</h3><table class="a-table"><tr><th>Code</th><th>Rewards</th></tr><tr><td><input class="a-clipboard__textInput" value="ZENLESSGIFT"></td><td><div class="align">Polychrome x50</div><div class="align">Denny x10000</div></td></tr></table><h3 id="hm_2">Livestream</h3><table class="a-table"><tr><th>Code</th><th>Rewards</th></tr><tr><td><input class="a-clipboard__textInput" value="EXPIRED"></td><td>Denny x1</td></tr></table>`
	candidates, err := parseHTML(page, "test", time.Now())
	if err != nil || len(candidates) != 1 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	if candidates[0].Code != "ZENLESSGIFT" || candidates[0].GameSlug != "zenless" || candidates[0].Rewards[1] != "Denny ×10,000" {
		t.Fatalf("candidate=%+v", candidates[0])
	}
}

func TestParseHTMLFixture(t *testing.T) {
	page, err := os.ReadFile("testdata/codes_page.html")
	if err != nil {
		t.Fatal(err)
	}
	observedAt := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	candidates, err := parseHTML(string(page), "https://game8.co/games/Zenless-Zone-Zero/archives/1", observedAt)
	if err != nil {
		t.Fatal(err)
	}
	active, expired := splitByStatus(t, candidates)
	wantActive := []string{"ZENLESSGIFT", "ZZZGRIND32", "ZZZINK32", "ZZZVOID32"}
	if !reflect.DeepEqual(active, wantActive) {
		t.Fatalf("active=%v want=%v", active, wantActive)
	}
	assertContains(t, expired, "ZZZ2YEAR", "ZZZ31REMIELLE", "ZZZCREATOR25")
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
