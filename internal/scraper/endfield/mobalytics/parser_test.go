package mobalytics

import (
	"os"
	"reflect"
	"sort"
	"testing"
	"time"

	"opengachacodes/internal/domain"
)

func TestParseMarkdownActiveCodes(t *testing.T) {
	page := `## Endfield Active Promo Codes

| ### Latest Codes | ### Rewards |
| --- | --- |
| ENDFIELDRENEW **1.4 Special Program Code** | * **Sticker: Safety Helmet** * **71600 T-Credits** **VALID UNTIL THE END OF THE VERSION 1.4!** |
| ZAU2SYXHWX5L4ZH | * 5000 T-Credits * 10 Arms INSP Kit |
| RETURNOFALL **Expired** | * **Oroberyl x500** |
| ENDFIELDGIFT | * **T-Creds x13,000** * **Advanced Combat Record x2** |
| ENDFIELD4PC **PC Only** | * **Oroberyl x150** |

## How to Redeem`
	// Used to expect 4 candidates because the Expired row was dropped; it is now
	// emitted as an expired code without rewards.
	candidates, err := parseMarkdown(page, "test", time.Now())
	if err != nil || len(candidates) != 5 {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	if candidates[0].Code != "ENDFIELDRENEW" || candidates[0].Rewards[1] != "T-Creds ×71,600" {
		t.Fatalf("candidate=%+v", candidates[0])
	}
	if candidates[1].Rewards[0] != "T-Creds ×5,000" || candidates[1].Rewards[1] != "Arms INSP Kit ×10" {
		t.Fatalf("candidate=%+v", candidates[1])
	}
	if candidates[2].Code != "RETURNOFALL" || candidates[2].Status != domain.StatusExpired || candidates[2].Rewards != nil {
		t.Fatalf("candidate=%+v", candidates[2])
	}
	if candidates[3].Code != "ENDFIELDGIFT" || candidates[3].Rewards[0] != "T-Creds ×13,000" {
		t.Fatalf("candidate=%+v", candidates[3])
	}
	if candidates[4].Code != "ENDFIELD4PC" || candidates[4].Rewards[0] != "Oroberyl ×150" {
		t.Fatalf("candidate=%+v", candidates[4])
	}
}

func TestParseMarkdownFixtureEmitsExpiredRows(t *testing.T) {
	markdown, err := os.ReadFile("testdata/redemption_codes.md")
	if err != nil {
		t.Fatal(err)
	}
	observedAt := time.Date(2026, 10, 7, 0, 0, 0, 0, time.UTC)
	candidates, err := parseMarkdown(string(markdown), "https://mobalytics.gg/arknights-endfield/guides/redemption-codes", observedAt)
	if err != nil {
		t.Fatal(err)
	}
	var active, expired []string
	for _, candidate := range candidates {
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
	if want := []string{"ENDFIELD4PC", "ENDFIELDGIFT", "ENDFIELDRENEW", "ZAU2SYXHWX5L4ZH"}; !reflect.DeepEqual(active, want) {
		t.Fatalf("active=%v want=%v", active, want)
	}
	if want := []string{"ALLFIELD", "RETURNOFALL"}; !reflect.DeepEqual(expired, want) {
		t.Fatalf("expired=%v want=%v", expired, want)
	}
}
