package fandom

import (
	"opengachacodes/internal/domain"
	"reflect"
	"testing"
	"time"
)

func TestParseHTMLCombinedTableAndExpiry(t *testing.T) {
	now := time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC)
	html := `<table><tr><th>Code</th><th>Server</th><th>Rewards</th><th>Duration</th></tr><tr><td>RAIL1234</td><td>Global</td><td><ul><li>Stellar Jade x 50</li><li>Credit x 1000</li></ul></td><td>July 20, 2026</td></tr><tr><td>CN1234</td><td>China</td><td>Credit</td><td>Permanent</td></tr><tr><td>OLD1234</td><td>Global</td><td>Credit</td><td>July 1, 2026</td></tr></table>`
	got, e := parseHTML(html, "test", now, 1)
	if e != nil || len(got) != 2 || got[0].Status != domain.StatusActive || got[0].ExpiresAt == nil || len(got[0].Rewards) != 2 || got[1].Status != domain.StatusExpired {
		t.Fatalf("got=%+v err=%v", got, e)
	}
}
func TestDurationAmbiguousIsUnknown(t *testing.T) {
	s, e := duration("Check in game", time.Now())
	if s != domain.StatusUnknown || e != nil {
		t.Fatalf("status=%v expiry=%v", s, e)
	}
}

func TestParseHTMLLiveCodeCellAndIndefiniteDuration(t *testing.T) {
	html := `<table><tr><th>Code</th><th>Server</th><th>Rewards</th><th>Duration</th></tr><tr><td><b><code>STARRAILGIFT</code></b><br><a>Quick Redeem</a></td><td>All</td><td><span class="item">Stellar Jade ×50</span><span class="item">Credit ×10000</span></td><td>Discovered: April 26, 2023 Valid: (indefinite)</td></tr></table>`
	got, err := parseHTML(html, "test", time.Now(), 1)
	if err != nil || len(got) != 1 {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	if got[0].Code != "STARRAILGIFT" || got[0].Status != domain.StatusActive || got[0].Region != "global" {
		t.Fatalf("candidate=%+v", got[0])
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
			page := `<table><tr><th>Code</th><th>Server</th><th>Rewards</th><th>Duration</th></tr><tr><td>` + tt.cell + `</td><td>All</td><td><span class="item">Credit ×100</span></td><td>Expired: July 1, 2026</td></tr></table>`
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
