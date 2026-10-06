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
	page := `<h3 id="hm_1">Livestream</h3><table class="a-table"><tr><th>Code</th><th>Reward</th></tr><tr><td><input class="a-clipboard__textInput" value="STREAMCODE"></td><td>T-Creds x1</td></tr></table><h3 id="hm_2">All Active Codes</h3><table class="a-table"><tr><th>Redeem Codes</th><th>Reward</th></tr><tr><td><input class="a-clipboard__textInput" value="ENDFIELDGIFT"></td><td><div class="align">T-Creds x13000</div><div class="align">Advanced Combat Record x2</div></td></tr></table><h3 id="hm_3">Expired</h3><table class="a-table"><tr><th>Code</th><th>Reward</th></tr><tr><td>OLDCODE</td><td>T-Creds x1</td></tr></table>`
	candidates, err := parseHTML(page, "test", time.Now())
	if err != nil || len(candidates) != 1 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	if candidates[0].Code != "ENDFIELDGIFT" || candidates[0].GameSlug != "endfield" || candidates[0].Rewards[0] != "T-Creds ×13,000" {
		t.Fatalf("candidate=%+v", candidates[0])
	}
}

func TestParseHTMLFixture(t *testing.T) {
	page, err := os.ReadFile("testdata/codes_page.html")
	if err != nil {
		t.Fatal(err)
	}
	observedAt := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	candidates, err := parseHTML(string(page), "https://game8.co/games/Arknights-Endfield/archives/1", observedAt)
	if err != nil {
		t.Fatal(err)
	}
	active, expired := splitByStatus(t, candidates)
	wantActive := []string{"ENDFIELD4PC", "ENDFIELDGIFT", "ENDFIELDSTEAM", "ZAU2SYXHWX5L4ZH"}
	if !reflect.DeepEqual(active, wantActive) {
		t.Fatalf("active=%v want=%v", active, wantActive)
	}
	assertContains(t, expired, "AKENDFIELDSUB", "ALLFIELD", "ENDFIELDRENEW", "RETURNOFALL")
}

// A code listed in both sections must be emitted once, as active, and codes are
// deduplicated case-insensitively.
func TestParseHTMLPrefersActiveOverExpiredDuplicate(t *testing.T) {
	page := `<h2 id="hl_1">Active Codes</h2><table class="a-table"><tr><th>Code</th><th>Reward</th></tr><tr><td><input class="a-clipboard__textInput" value="DUPCODE"></td><td>Oroberyl x1</td></tr><tr><td><input class="a-clipboard__textInput" value="endfieldgift"></td><td>Oroberyl x2</td></tr></table><h2 id="hl_2">Expired Codes</h2><table class="a-table"><tr><th>Code</th><th>Reward</th></tr><tr><td>dupcode Expired 1/1/2026</td><td>Oroberyl x1</td></tr><tr><td>ENDFIELDGIFT</td><td>Oroberyl x2</td></tr><tr><td>OLDONLY</td><td>Oroberyl x3</td></tr></table>`
	candidates, err := parseHTML(page, "test", time.Now())
	if err != nil || len(candidates) != 3 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	if candidates[0].Code != "DUPCODE" || candidates[0].Status != domain.StatusActive {
		t.Fatalf("candidate=%+v", candidates[0])
	}
	if candidates[1].Code != "endfieldgift" || candidates[1].Status != domain.StatusActive || candidates[1].Rewards[0] != "Oroberyl ×2" {
		t.Fatalf("candidate=%+v", candidates[1])
	}
	if candidates[2].Code != "OLDONLY" || candidates[2].Status != domain.StatusExpired || candidates[2].Rewards != nil {
		t.Fatalf("candidate=%+v", candidates[2])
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
