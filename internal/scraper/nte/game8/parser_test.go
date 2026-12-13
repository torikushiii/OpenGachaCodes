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

// Used to assert that the expired table was skipped; expired codes are now
// emitted with StatusExpired and no rewards.
func TestParseHTMLKeepsActiveAndExpiredCodes(t *testing.T) {
	now := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	page := `<h3 id="hm_1">All Active Redeem Codes</h3><table class="a-table"><tr><th>Redeem Code</th><th>Rewards</th></tr><tr><td><input class="a-clipboard__textInput" value="NTEGIFT"><span>Expiry Date: 05/13/2026 (Expiry date passed but code is still active)</span></td><td><div class="align">・ Annulith x50</div><div class="align">・ Fons x20000</div></td></tr></table><h2 id="hl_2">Expired Codes</h2><h3 id="hm_2">Expired</h3><table class="a-table"><tr><th>Code</th><th>Rewards</th></tr><tr><td><input class="a-clipboard__textInput" value="OLDCODE"></td><td>Annulith x1</td></tr></table>`
	candidates, err := parseHTML(page, "test", now)
	if err != nil || len(candidates) != 2 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	active := candidates[0]
	if active.Code != "NTEGIFT" || active.GameSlug != "nte" || active.Status != domain.StatusActive || active.ExpiresAt != nil {
		t.Fatalf("candidate=%+v", active)
	}
	if active.Rewards[0] != "Annulith ×50" || active.Rewards[1] != "Fons ×20,000" {
		t.Fatalf("rewards=%+v", active.Rewards)
	}
	expired := candidates[1]
	if expired.Code != "OLDCODE" || expired.Status != domain.StatusExpired {
		t.Fatalf("candidate=%+v", expired)
	}
	if expired.Rewards != nil || expired.ExpiresAt != nil {
		t.Fatalf("expired candidate=%+v", expired)
	}
}

func TestExpiration(t *testing.T) {
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	for input, want := range map[string]string{
		"Expiry Date: 12/13/2026 23:59 (PST)": "2026-12-14T07:59:00Z",
		"Expiry Date: 7/1/2026 23:59 (PDT)":   "2026-07-02T06:59:00Z",
		"Expiry Date: 12/13/2026 10:00 (UTC)": "2026-12-13T10:00:00Z",
		"Expiry Date: 05/13/2026":             "2026-05-13T00:00:00Z",
		"Expiry Date: 12/13/2026 23:59 (XYZ)": "",
		"Expiry Date: TBD":                    "",
	} {
		got := ""
		if expires := expiration(input, now); expires != nil {
			got = expires.Format(time.RFC3339)
		}
		if got != want {
			t.Errorf("expiration(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestParseHTMLFixture(t *testing.T) {
	page, err := os.ReadFile("testdata/codes_page.html")
	if err != nil {
		t.Fatal(err)
	}
	observedAt := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	candidates, err := parseHTML(string(page), "https://game8.co/games/NTE/archives/1", observedAt)
	if err != nil {
		t.Fatal(err)
	}
	active, expired := splitByStatus(t, candidates)
	wantActive := []string{"BLACKBIRDHERE", "BLACKBIRDINNTE", "COMEBACK", "DREAMWALK0603", "NTEGIFT", "NTEKokushi", "NTEMusou", "NTENENE", "RACENOLIMIT", "TOMATO100", "WONDERLOGGIFT", "ZANKOU0819"}
	if !reflect.DeepEqual(active, wantActive) {
		t.Fatalf("active=%v want=%v", active, wantActive)
	}
	assertContains(t, expired, "FOGDENGAME", "EYEOFDELUSION", "SUMMERTIME")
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
