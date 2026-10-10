package game8

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"opengachacodes/internal/domain"
)

func TestParseHTMLFixture(t *testing.T) {
	page, err := os.ReadFile("testdata/codes_page.html")
	if err != nil {
		t.Fatal(err)
	}
	observedAt := time.Date(2026, 10, 11, 0, 0, 0, 0, time.UTC)
	candidates, err := parseHTML(string(page), DefaultPageURL, observedAt)
	if err != nil {
		t.Fatal(err)
	}
	wantActive := map[string][]string{
		"NIGHTMARECARNIVAL": {"Crystals \u00d71,000"},
		"CZNNEWPDGIFT3RD":   {"Signal Amplification Anchor \u00d710"},
		"CZNNEWPDGIFT2ND":   {"Signal Amplification Anchor \u00d710"},
		"CZNNEWPDGIFT1ST":   {"Signal Amplification Anchor \u00d710"},
		"epicwithczn":       {"Rescue Anchor \u00d73", "Unit \u00d7300,000"},
	}
	wantExpired := map[string]bool{
		"CZNS40729START": true, "MAYTHE4THCZN": true, "2026CZNNEWS2": true,
		"CZNHALFANNIV": true, "CZN0418ARISE": true,
	}
	if len(candidates) != len(wantActive)+len(wantExpired) {
		t.Fatalf("candidates=%+v", candidates)
	}
	seen := make(map[string]bool)
	for _, candidate := range candidates {
		key := strings.ToUpper(candidate.Code)
		if seen[key] {
			t.Fatalf("duplicate candidate %q", candidate.Code)
		}
		seen[key] = true
		if candidate.GameSlug != "czn" || candidate.SourceID != "czn-game8" || candidate.SourceURL != DefaultPageURL || candidate.Region != "global" || candidate.Authority != domain.AuthorityCommunity || !candidate.ObservedAt.Equal(observedAt) {
			t.Fatalf("candidate=%+v", candidate)
		}
		if candidate.ExpiresAt != nil {
			t.Fatalf("invented expiration for month/day duration: %+v", candidate)
		}
		if candidate.Status == domain.StatusExpired {
			if !wantExpired[candidate.Code] || candidate.Rewards != nil {
				t.Fatalf("expired candidate=%+v", candidate)
			}
			continue
		}
		if candidate.Status != domain.StatusActive || !reflect.DeepEqual(candidate.Rewards, wantActive[candidate.Code]) {
			t.Fatalf("active candidate=%+v want rewards=%v", candidate, wantActive[candidate.Code])
		}
	}
}

func TestParseHTMLHeadingHierarchyAndDuplicates(t *testing.T) {
	page := `<h2>Expired Coupons</h2>
		<table class="a-table"><tr><th>Code</th></tr><tr><td>GiftCode</td></tr><tr><td>OLDCODE</td></tr><tr><td>Copied</td></tr></table>
		<h2>All Active Coupons</h2><h3>Event Coupons</h3>
		<div><table class="a-table"><tr><th>Rewards</th><th>Coupon Code</th></tr>
		<tr><td>Crystals x500</td><td><input class="a-clipboard__textInput" value="GIFTCODE"></td></tr>
		<tr><td>Crystals x500</td><td><input class="a-clipboard__textInput" value="giftcode"></td></tr></table></div>
		<h3>Expired Coupons</h3>
		<table class="a-table"><tr><th>Code</th><th>Rewards</th></tr><tr><td>H3EXPIRED</td><td>Crystals x1</td></tr></table>
		<h2>How to Redeem</h2><h3>Example</h3>
		<table class="a-table"><tr><th>Code</th><th>Rewards</th></tr><tr><td><input class="a-clipboard__textInput" value="EXAMPLECODE"></td><td>Crystals x1</td></tr></table>`
	candidates, err := parseHTML(page, "test", time.Now())
	if err != nil || len(candidates) != 3 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	if candidates[0].Code != "GIFTCODE" || candidates[0].Status != domain.StatusActive || !reflect.DeepEqual(candidates[0].Rewards, []string{"Crystals \u00d7500"}) {
		t.Fatalf("active candidate=%+v", candidates[0])
	}
	for i, code := range []string{"OLDCODE", "H3EXPIRED"} {
		candidate := candidates[i+1]
		if candidate.Code != code || candidate.Status != domain.StatusExpired || candidate.Rewards != nil || candidate.ExpiresAt != nil {
			t.Fatalf("expired candidate=%+v", candidate)
		}
	}
}

func TestParseHTMLRewards(t *testing.T) {
	page := `<h3>All Active Coupons</h3><table class="a-table">
		<tr><th>Code</th><th>Rewards</th></tr><tr>
		<td><input class="a-clipboard__textInput" value="REWARDTEST"></td>
		<td><div class="align">&bull; <a>Signal
		Amplification Anchor</a> x10</div>
		<div class="align">Unit x300000<br>Unit x300,000</div>
		<ul><li>&#12539; Crystals x1,000</li></ul><script>ignore()</script></td>
		</tr></table>`
	candidates, err := parseHTML(page, "test", time.Now())
	if err != nil || len(candidates) != 1 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	want := []string{"Signal Amplification Anchor \u00d710", "Unit \u00d7300,000", "Crystals \u00d71,000"}
	if !reflect.DeepEqual(candidates[0].Rewards, want) {
		t.Fatalf("rewards=%v want=%v", candidates[0].Rewards, want)
	}
}

func TestParseHTMLNoActiveCoupons(t *testing.T) {
	tests := []struct {
		name string
		page string
		want int
	}{
		{name: "no coupons", page: `<h2>All Chaos Zero Nightmare Coupons Redeem Codes</h2><h3>No Active Coupons Yet</h3><p>No coupons have been released.</p><h3>Expired Coupons</h3><p>There are currently no expired redeem codes.</p>`},
		{name: "expired only", page: `<h3>No Active Coupons Yet</h3><h3>Expired Coupons</h3><table class="a-table"><tr><th>Code</th></tr><tr><td>OLDCODE</td></tr></table>`, want: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			candidates, err := parseHTML(tt.page, "test", time.Now())
			if err != nil || len(candidates) != tt.want {
				t.Fatalf("candidates=%+v err=%v", candidates, err)
			}
			for _, candidate := range candidates {
				if candidate.Status != domain.StatusExpired {
					t.Fatalf("candidate=%+v", candidate)
				}
			}
		})
	}
}

func TestParseHTMLErrors(t *testing.T) {
	tests := map[string]string{
		"missing section": `<html><body>Access denied</body></html>`,
		"missing table":   `<h3>All Active Coupons</h3><p>Codes</p>`,
		"missing headers": `<h3>All Active Coupons</h3><table class="a-table"><tr><th>Other</th></tr></table>`,
		"missing rewards": `<h3>All Active Coupons</h3><table class="a-table"><tr><th>Code</th></tr><tr><td><input class="a-clipboard__textInput" value="GIFTCODE"></td></tr></table>`,
		"invalid code":    `<h3>All Active Coupons</h3><table class="a-table"><tr><th>Code</th><th>Rewards</th></tr><tr><td><input class="a-clipboard__textInput" value="not a code"></td><td>Crystals x1</td></tr></table>`,
	}
	for name, page := range tests {
		t.Run(name, func(t *testing.T) {
			if candidates, err := parseHTML(page, "test", time.Now()); err == nil {
				t.Fatalf("expected error, candidates=%+v", candidates)
			}
		})
	}
}
