package wikigg

import (
	"reflect"
	"testing"
	"time"

	"opengachacodes/internal/domain"
)

func TestParseRedemptionCodes(t *testing.T) {
	const table = `<table class="wikitable sortable"><tr>
		<th>Code</th><th>Server</th><th>Rewards</th><th>Duration</th></tr>`
	page := `<h3><span id="Active">Active</span></h3>` + table + `
		<tr><td><code>NEWFEDERATION</code></td><td>All</td>
		<td><span class="card-list-container">
		<div class="card-container"><img alt="Astrite"><span class="card-text"> 100</span></div>
		<div class="card-container"><img alt="Premium Resonance Potion"><span class="card-text"> 3</span></div>
		</span></td><td class="bg-new text-background">Discovered: December 11, 2026 03:00 (PT)<br>
		<b>Valid until: December 13, 2026 08:00 (PT)</b></td></tr>
		<tr><td><code>WUTHERINGGIFT</code></td><td>All</td><td></td><td>Valid until: Unknown</td></tr>
		<tr><td><code>CNCODE</code></td><td>China</td><td></td><td>Valid until: Unknown</td></tr>
		</table><h3><span id="Expired">Expired</span></h3>` + table + `
		<tr><td><code>FALLINGSANCTUM</code></td><td>All</td><td></td>
		<td class="bg-old text-background">Valid until: September 21, 2026 08:59 (PT)</td></tr>
		<tr><td><code><b>PTTMYZSOM</b></code></td><td>All</td><td></td><td>Valid until: Unknown</td></tr>
		</table>`
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	codes, err := parseHTML(page, DefaultPageURL, now)
	if err != nil || len(codes) != 4 {
		t.Fatalf("codes=%+v err=%v", codes, err)
	}
	active := codes[0]
	if active.Code != "NEWFEDERATION" || active.Status != domain.StatusActive || active.SourceID != "wuwa-wikigg" || active.GameSlug != "wuwa" {
		t.Fatalf("active=%+v", active)
	}
	if !reflect.DeepEqual(active.Rewards, []string{"Astrite \u00d7100", "Premium Resonance Potion \u00d73"}) {
		t.Fatalf("rewards=%v", active.Rewards)
	}
	winter := time.Date(2026, 12, 13, 16, 0, 0, 0, time.UTC)
	summer := time.Date(2026, 9, 21, 15, 59, 0, 0, time.UTC)
	if active.ExpiresAt == nil || !active.ExpiresAt.Equal(winter) || codes[2].ExpiresAt == nil || !codes[2].ExpiresAt.Equal(summer) {
		t.Fatalf("winter=%v summer=%v", active.ExpiresAt, codes[2].ExpiresAt)
	}
	if codes[1].ExpiresAt != nil || codes[1].Status != domain.StatusActive || codes[3].ExpiresAt != nil || codes[3].Status != domain.StatusExpired {
		t.Fatalf("unknown deadlines: %+v %+v", codes[1], codes[3])
	}
	codes, err = parseHTML(page, DefaultPageURL, winter)
	if err != nil || len(codes) == 0 || codes[0].Status != domain.StatusExpired {
		t.Fatalf("at expiration: codes=%+v err=%v", codes, err)
	}
}

func TestParseMissingTables(t *testing.T) {
	if _, err := parseHTML("<html>Access denied</html>", DefaultPageURL, time.Now()); err == nil {
		t.Fatal("expected missing code table error")
	}
}
