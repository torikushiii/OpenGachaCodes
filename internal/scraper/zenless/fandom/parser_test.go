package fandom

import (
	"reflect"
	"testing"
	"time"

	"opengachacodes/internal/domain"
)

func TestParseHTMLCodesRegionsAndDuration(t *testing.T) {
	now := time.Date(2026, 7, 13, 12, 0, 0, 0, time.UTC)
	page := `<table><tr><th>Code</th><th>Server</th><th>Rewards</th><th>Duration</th></tr><tr><td><code>ZZZSTEAM</code><a>Quick Redeem</a></td><td>All</td><td><span class="item">Polychrome ×60</span><span class="item">Denny ×6,666</span></td><td>Valid until: July 29, 2026</td></tr><tr><td><code>ASIAONLY</code></td><td>Asia</td><td><span class="item">Denny ×20,000</span></td><td>Valid until: Unknown</td></tr><tr><td><code>OLDCODE</code></td><td>All</td><td>Denny</td><td>Expired: July 1, 2026</td></tr><tr><td><code>CNCODE</code></td><td>China</td><td>Denny</td><td>Valid until: Unknown</td></tr></table>`
	candidates, err := parseHTML(page, "test", now, 10)
	if err != nil || len(candidates) != 3 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	if candidates[0].Status != domain.StatusActive || candidates[0].ExpiresAt == nil || candidates[0].Region != "global" {
		t.Fatalf("candidate=%+v", candidates[0])
	}
	if candidates[1].Status != domain.StatusActive || candidates[1].Region != "global" {
		t.Fatalf("candidate=%+v", candidates[1])
	}
	if candidates[2].Status != domain.StatusExpired {
		t.Fatalf("candidate=%+v", candidates[2])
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
