package game8

import (
	"reflect"
	"testing"
	"time"

	"opengachacodes/internal/domain"
)

func TestParseHTMLPetitPlanetCodes(t *testing.T) {
	page := `<h2>All Active Petit Planet Codes (December 2026)</h2>
	<h3>List of Working Redeem Codes</h3>
	<table class="a-table">
	<tr><th>Redeem Codes</th><th>Rewards</th></tr>
	<tr><td><div class="a-clipboard__container">
	<input class="a-clipboard__textInput" value="PTPLCOZYGIFT">
	<div>Copied</div></div><a>Redeem Code Link</a><br>
	<b>Date Added</b>: 12/11 (NEW)<br><b>Expiry</b>: 1/5/2027 23:59 (UTC+8)</td>
	<td><div class="align"><a><img alt="Curio Sea Whistle"> Curio Sea Whistle</a> x5</div></td></tr>
	<tr><td><input class="a-clipboard__textInput" value="PTPL1204PLANET">
	<b>Expiry</b>: Unknown</td>
	<td><div class="align">Dough x100</div><div class="align">Broken Seashell x10</div></td></tr>
	</table>
	<h2>Expired Petit Planet Codes</h2><h3>List of Expired Codes</h3>
	<table class="a-table"><tr><th>Code</th></tr><tr><td>OLDCODE</td></tr></table>`
	now := time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)
	codes, err := parseHTML(page, DefaultPageURL, now)
	if err != nil || len(codes) != 3 {
		t.Fatalf("codes=%+v err=%v", codes, err)
	}
	for _, c := range codes {
		if c.GameSlug != "petitplanet" || c.SourceID != "petitplanet-game8" || c.SourceURL != DefaultPageURL || !c.ObservedAt.Equal(now) {
			t.Fatalf("unexpected metadata: %+v", c)
		}
	}
	wantExpiry := time.Date(2027, 1, 5, 15, 59, 0, 0, time.UTC)
	if c := codes[0]; c.Code != "PTPLCOZYGIFT" || c.Status != domain.StatusActive || c.ExpiresAt == nil || !c.ExpiresAt.Equal(wantExpiry) || !reflect.DeepEqual(c.Rewards, []string{"Curio Sea Whistle \u00d75"}) {
		t.Fatalf("dated code=%+v", c)
	}
	if c := codes[1]; c.Code != "PTPL1204PLANET" || c.ExpiresAt != nil || !reflect.DeepEqual(c.Rewards, []string{"Dough \u00d7100", "Broken Seashell \u00d710"}) {
		t.Fatalf("undated code=%+v", c)
	}
	if c := codes[2]; c.Code != "OLDCODE" || c.Status != domain.StatusExpired || c.Rewards != nil || c.ExpiresAt != nil {
		t.Fatalf("expired code=%+v", c)
	}
}
