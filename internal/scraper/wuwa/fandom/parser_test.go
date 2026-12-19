package fandom

import (
	"os"
	"reflect"
	"sort"
	"testing"
	"time"

	"opengachacodes/internal/domain"
)

func TestParseHTMLCodesRewardsAndDuration(t *testing.T) {
	now := time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC)
	page := `<table><tr><th>Used?</th><th>Code</th><th>Server</th><th>Rewards</th><th>Duration</th></tr><tr><td></td><td><code>WUTHERINGGIFT</code></td><td>All</td><td><div class="card-container"><img alt="Astrite"><span class="card-text">50</span></div><div class="card-container"><img alt="Shell Credit"><span class="card-text">10,000</span></div></td><td>Valid until: Unknown</td></tr><tr><td></td><td><code>OLDCODE</code></td><td>All</td><td><div class="card-container"><img alt="Astrite"><span class="card-text">100</span></div></td><td>Valid until: July 1, 2026</td></tr><tr><td></td><td><code>CNCODE</code></td><td>China</td><td>Astrite</td><td>Valid until: Unknown</td></tr></table>`
	candidates, err := parseHTML(page, "test", now, 10)
	if err != nil || len(candidates) != 2 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	if candidates[0].Status != domain.StatusActive || candidates[0].GameSlug != "wuwa" || candidates[0].Rewards[1] != "Shell Credit ×10,000" {
		t.Fatalf("candidate=%+v", candidates[0])
	}
	if candidates[1].Status != domain.StatusExpired || candidates[1].ExpiresAt == nil {
		t.Fatalf("candidate=%+v", candidates[1])
	}
}

func TestParseHTMLFixtureHonoursDurationClass(t *testing.T) {
	page, err := os.ReadFile("testdata/redemption_codes.html")
	if err != nil {
		t.Fatal(err)
	}
	observedAt := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	candidates, err := parseHTML(string(page), "https://wutheringwaves.fandom.com/wiki/Redemption_Code", observedAt, 143093)
	if err != nil {
		t.Fatal(err)
	}
	byCode := make(map[string]domain.CodeCandidate, len(candidates))
	for _, candidate := range candidates {
		byCode[candidate.Code] = candidate
	}
	var active []string
	for code, candidate := range byCode {
		if candidate.Status != domain.StatusExpired {
			active = append(active, code)
		}
	}
	sort.Strings(active)
	if want := []string{"WUTHERINGGIFT"}; !reflect.DeepEqual(active, want) {
		t.Fatalf("active=%v want=%v", active, want)
	}
	for _, code := range []string{"WUWA4PC", "PTTMYZSOM", "BAHAMUTKXMHM", "DCARD3VN7M"} {
		candidate, ok := byCode[code]
		if !ok || candidate.Status != domain.StatusExpired {
			t.Errorf("code %q: candidate=%+v ok=%v", code, candidate, ok)
		}
	}
	// A bg-old row without a usable date stays expired without an expiry date,
	// a bg-old row with a past date keeps it.
	if candidate := byCode["WUWA4PC"]; candidate.ExpiresAt != nil {
		t.Errorf("WUWA4PC expiresAt=%v want nil", candidate.ExpiresAt)
	}
	if candidate := byCode["HEARTOFSWORD"]; candidate.ExpiresAt == nil {
		t.Errorf("HEARTOFSWORD expiresAt=nil want a date")
	}
}

func TestParseHTMLMultipleCodesInOneCell(t *testing.T) {
	tests := []struct {
		name string
		cell string
		want []string
	}{
		{"code tags split by br", `<code>FIRST123</code><br><code>SECOND456</code>`, []string{"FIRST123", "SECOND456"}},
		{"adjacent code tags", `<code>FIRST123</code><code>SECOND456</code>`, []string{"FIRST123", "SECOND456"}},
		{"plain text split by br", `FIRST123<br>SECOND456<br/>THIRD789`, []string{"FIRST123", "SECOND456", "THIRD789"}},
		{"br inside nested markup", `<b>FIRST123<br><i>SECOND456</i></b>`, []string{"FIRST123", "SECOND456"}},
		{"markup inside one code", `FIRST<b>123</b>`, []string{"FIRST123"}},
		{"redeem link is not a code", `<code>FIRST123</code><br><a>Quick Redeem</a>`, []string{"FIRST123"}},
		{"plain text with redeem link", `FIRST123<br><a>Quick Redeem</a>`, []string{"FIRST123"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page := `<table><tr><th>Code</th><th>Server</th><th>Rewards</th><th>Duration</th></tr><tr><td>` + tt.cell + `</td><td>All</td><td><div class="card-container"><img alt="Astrite"><span class="card-text">50</span></div></td><td>Expired: July 1, 2026</td></tr></table>`
			candidates, err := parseHTML(page, "test", time.Date(2026, 7, 15, 0, 0, 0, 0, time.UTC), 1)
			if err != nil {
				t.Fatal(err)
			}
			var codes []string
			for _, candidate := range candidates {
				codes = append(codes, candidate.Code)
				if len(candidate.Rewards) != 1 || candidate.Status != domain.StatusExpired {
					t.Errorf("code %q does not share the row's rewards and status: %+v", candidate.Code, candidate)
				}
			}
			if !reflect.DeepEqual(codes, tt.want) {
				t.Fatalf("codes=%q want=%q", codes, tt.want)
			}
		})
	}
}
